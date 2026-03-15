package middleware

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

func contextWithUser(ctx context.Context, user *domain.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// DevAuthMiddleware provides a fake authentication bypass for local development.
// It injects a hardcoded admin user into the request context, skipping OIDC entirely.
type DevAuthMiddleware struct {
	userStore UserStore
}

// NewDevAuthMiddleware creates a dev auth middleware.
// If userStore is provided, the dev user is upserted into the store on each request.
func NewDevAuthMiddleware(userStore UserStore) *DevAuthMiddleware {
	return &DevAuthMiddleware{userStore: userStore}
}

// Middleware returns an HTTP middleware that injects a dev user.
func (d *DevAuthMiddleware) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var user *domain.User

			if d.userStore != nil {
				// Upsert dev user into user store so admin list shows them
				u, err := d.userStore.Upsert(r.Context(), "dev-admin", "Dev Admin", "dev@localhost")
				if err != nil {
					log.Printf("WARNING: failed to upsert dev user: %v", err)
					// Fall back to in-memory user
					user = &domain.User{
						SubjectID:   "dev-admin",
						DisplayName: "Dev Admin",
						Email:       "dev@localhost",
						Role:        domain.UserRoleAdmin,
						IsActive:    true,
					}
				} else {
					user = u
					// Ensure dev user is always admin in dev mode
					if user.Role != domain.UserRoleAdmin {
						user.Role = domain.UserRoleAdmin
					}
				}
			} else {
				user = &domain.User{
					SubjectID:   "dev-admin",
					DisplayName: "Dev Admin",
					Email:       "dev@localhost",
					Role:        domain.UserRoleAdmin,
					IsActive:    true,
				}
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
	json.NewEncoder(w).Encode(user)
}

// HandleLogout is a no-op for dev mode.
func (d *DevAuthMiddleware) HandleLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"logged out"}`))
}
