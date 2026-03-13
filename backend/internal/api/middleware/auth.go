package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// contextKey is an unexported type for context keys to avoid collisions
type contextKey int

const (
	userContextKey contextKey = iota
)

// AuthConfig holds the configuration for OIDC authentication
type AuthConfig struct {
	OIDCIssuerURL string // OIDC provider issuer URL
	ClientID      string // OAuth2 client ID
	ClientSecret  string // OAuth2 client secret
	SessionSecret string // Secret key for signing JWT sessions
	CookieName    string // Name of the session cookie (default: "aiexphub_session")
	RedirectURL   string // OAuth2 redirect URL
	FrontendURL   string // Frontend URL for redirects after auth
}

// UserStore defines the interface for user persistence operations
type UserStore interface {
	GetBySubjectID(ctx context.Context, subjectID string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
}

// AuthMiddleware provides OIDC-based authentication middleware
type AuthMiddleware struct {
	config       AuthConfig
	provider     *oidc.Provider
	verifier     *oidc.IDTokenVerifier
	oauth2Config oauth2.Config
	userStore    UserStore
}

// Claims represents the JWT claims stored in session cookies
type Claims struct {
	SubjectID   string          `json:"subject_id"`
	DisplayName string          `json:"display_name"`
	Role        domain.UserRole `json:"role"`
	jwt.RegisteredClaims
}

// NewAuthMiddleware creates a new authentication middleware instance
func NewAuthMiddleware(ctx context.Context, cfg AuthConfig, userStore UserStore) (*AuthMiddleware, error) {
	if cfg.CookieName == "" {
		cfg.CookieName = "aiexphub_session"
	}

	// Initialize OIDC provider
	provider, err := oidc.NewProvider(ctx, cfg.OIDCIssuerURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create OIDC provider: %w", err)
	}

	// Create ID token verifier
	verifier := provider.Verifier(&oidc.Config{
		ClientID: cfg.ClientID,
	})

	// Configure OAuth2
	oauth2Config := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}

	return &AuthMiddleware{
		config:       cfg,
		provider:     provider,
		verifier:     verifier,
		oauth2Config: oauth2Config,
		userStore:    userStore,
	}, nil
}

// Middleware returns an HTTP middleware that validates session cookies
func (am *AuthMiddleware) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract session cookie
			cookie, err := r.Cookie(am.config.CookieName)
			if err != nil {
				am.unauthorized(w, "missing session cookie")
				return
			}

			// Parse and validate JWT
			claims := &Claims{}
			token, err := jwt.ParseWithClaims(cookie.Value, claims, func(token *jwt.Token) (interface{}, error) {
				// Validate signing method
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(am.config.SessionSecret), nil
			})

			if err != nil || !token.Valid {
				am.unauthorized(w, "invalid session token")
				return
			}

			// Get user from database
			user, err := am.userStore.GetBySubjectID(r.Context(), claims.SubjectID)
			if err != nil {
				am.unauthorized(w, "user not found")
				return
			}

			// Store user in request context
			ctx := context.WithValue(r.Context(), userContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// HandleCallback handles the OAuth2 callback from the OIDC provider
func (am *AuthMiddleware) HandleCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract authorization code
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing authorization code", http.StatusBadRequest)
		return
	}

	// Exchange code for tokens
	oauth2Token, err := am.oauth2Config.Exchange(ctx, code)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to exchange token: %v", err), http.StatusInternalServerError)
		return
	}

	// Extract ID token
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "no id_token in token response", http.StatusInternalServerError)
		return
	}

	// Verify ID token
	idToken, err := am.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to verify ID token: %v", err), http.StatusInternalServerError)
		return
	}

	// Extract claims from ID token
	var claims struct {
		Subject string `json:"sub"`
		Name    string `json:"name"`
		Email   string `json:"email"`
	}
	if err := idToken.Claims(&claims); err != nil {
		http.Error(w, fmt.Sprintf("failed to parse claims: %v", err), http.StatusInternalServerError)
		return
	}

	// Look up or create user
	user, err := am.userStore.GetBySubjectID(ctx, claims.Subject)
	if err != nil {
		// User doesn't exist, create new user
		displayName := claims.Name
		if displayName == "" {
			displayName = claims.Email
		}

		user = &domain.User{
			SubjectID:   claims.Subject,
			DisplayName: displayName,
			Role:        domain.UserRoleViewer, // Default role
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := am.userStore.Create(ctx, user); err != nil {
			http.Error(w, fmt.Sprintf("failed to create user: %v", err), http.StatusInternalServerError)
			return
		}
	}

	// Create session JWT
	sessionToken, err := am.createSessionToken(user)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create session: %v", err), http.StatusInternalServerError)
		return
	}

	// Set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     am.config.CookieName,
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   86400 * 7, // 7 days
	})

	// Redirect to frontend
	redirectURL := am.config.FrontendURL
	if redirectURL == "" {
		redirectURL = "/"
	}
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

// HandleMe returns the currently authenticated user as JSON
func (am *AuthMiddleware) HandleMe(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, fmt.Sprintf("failed to encode response: %v", err), http.StatusInternalServerError)
		return
	}
}

// HandleLogin initiates the OIDC login flow by redirecting to the identity provider
func (am *AuthMiddleware) HandleLogin(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	if state == "" {
		state = "default"
	}
	http.Redirect(w, r, am.oauth2Config.AuthCodeURL(state), http.StatusFound)
}

// HandleLogout clears the session cookie and logs out the user
func (am *AuthMiddleware) HandleLogout(w http.ResponseWriter, r *http.Request) {
	// Clear session cookie by setting MaxAge to -1
	http.SetCookie(w, &http.Cookie{
		Name:     am.config.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("logged out"))
}

// UserFromContext extracts the authenticated user from the request context
func UserFromContext(ctx context.Context) (*domain.User, bool) {
	user, ok := ctx.Value(userContextKey).(*domain.User)
	return user, ok
}

// createSessionToken creates a signed JWT session token for the user
func (am *AuthMiddleware) createSessionToken(user *domain.User) (string, error) {
	claims := &Claims{
		SubjectID:   user.SubjectID,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "aiexphub",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(am.config.SessionSecret))
}

// unauthorized writes a 401 Unauthorized response
func (am *AuthMiddleware) unauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// GetOAuth2Config returns the OAuth2 configuration for initiating login flows
func (am *AuthMiddleware) GetOAuth2Config() *oauth2.Config {
	return &am.oauth2Config
}

// ErrUserNotFound is returned when a user is not found in the store
var ErrUserNotFound = errors.New("user not found")
