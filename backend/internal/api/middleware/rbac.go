package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// writeJSONError writes a JSON error response
func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// roleLevel returns the numeric level of a role for hierarchy comparison.
// Higher values indicate more permissions: admin(3) > editor(2) > viewer(1)
func roleLevel(role domain.UserRole) int {
	switch role {
	case domain.UserRoleAdmin:
		return 3
	case domain.UserRoleEditor:
		return 2
	case domain.UserRoleViewer:
		return 1
	default:
		return 0
	}
}

// RequireRole returns a middleware that enforces a minimum role requirement.
// Users with roles at or above the minimum level are allowed to proceed.
func RequireRole(minRole domain.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user from context
			user, ok := UserFromContext(r.Context())
			if !ok || user == nil {
				writeJSONError(w, http.StatusUnauthorized, "authentication required")
				return
			}

			// Check if user's role meets minimum requirement
			if roleLevel(user.Role) < roleLevel(minRole) {
				writeJSONError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			// User is authorized, proceed to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAdmin is a convenience wrapper that requires admin role.
func RequireAdmin() func(http.Handler) http.Handler {
	return RequireRole(domain.UserRoleAdmin)
}

// RequireEditor is a convenience wrapper that requires editor role or higher.
func RequireEditor() func(http.Handler) http.Handler {
	return RequireRole(domain.UserRoleEditor)
}

// RequireViewer is a convenience wrapper that requires viewer role or higher.
func RequireViewer() func(http.Handler) http.Handler {
	return RequireRole(domain.UserRoleViewer)
}

// RequireOwnerOrAdmin returns a middleware that allows access if the user is either:
// - An admin (unrestricted access)
// - An editor who owns the resource (determined by getOwnerID)
//
// This is useful for endpoints where editors can only modify their own experiments.
func RequireOwnerOrAdmin(getOwnerID func(r *http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user from context
			user, ok := UserFromContext(r.Context())
			if !ok || user == nil {
				writeJSONError(w, http.StatusUnauthorized, "authentication required")
				return
			}

			// Admins have unrestricted access
			if user.Role == domain.UserRoleAdmin {
				next.ServeHTTP(w, r)
				return
			}

			// For editors, check if they own the resource
			if user.Role == domain.UserRoleEditor {
				ownerID := getOwnerID(r)
				if ownerID == user.SubjectID {
					next.ServeHTTP(w, r)
					return
				}
			}

			// User is not admin and not owner
			writeJSONError(w, http.StatusForbidden, "access denied: you can only modify your own resources")
		})
	}
}
