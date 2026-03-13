package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

func contextWithUser(ctx context.Context, user *domain.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// DevAuthMiddleware provides a fake authentication bypass for local development.
// It injects a hardcoded admin user into the request context, skipping OIDC entirely.
type DevAuthMiddleware struct{}

// NewDevAuthMiddleware creates a dev auth middleware.
func NewDevAuthMiddleware() *DevAuthMiddleware {
	return &DevAuthMiddleware{}
}

// Middleware returns an HTTP middleware that injects a dev user.
func (d *DevAuthMiddleware) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := &domain.User{
				SubjectID:   "dev-admin",
				DisplayName: "Dev Admin",
				Role:        domain.UserRoleAdmin,
			}
			ctx := contextWithUser(r.Context(), user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// HandleCallback is a no-op for dev mode.
func (d *DevAuthMiddleware) HandleCallback(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusFound)
}

// HandleLogin is a no-op for dev mode - redirect straight to app.
func (d *DevAuthMiddleware) HandleLogin(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusFound)
}

// HandleMe returns the dev user.
func (d *DevAuthMiddleware) HandleMe(w http.ResponseWriter, r *http.Request) {
	user, _ := UserFromContext(r.Context())
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"subject_id":   user.SubjectID,
		"display_name": user.DisplayName,
		"role":         user.Role,
	})
}

// HandleLogout is a no-op for dev mode.
func (d *DevAuthMiddleware) HandleLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"logged out"}`))
}
