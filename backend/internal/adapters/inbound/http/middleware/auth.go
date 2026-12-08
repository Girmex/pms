package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/domain"
	"pms-backend/internal/ports"
)

type contextKey string

const AuthUserKey contextKey = "auth_user"

func SetAuthCookie(w http.ResponseWriter, token string, secure bool, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	})
}

func ClearAuthCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func GetAuthUser(ctx context.Context) *domain.AuthUser {
	u, _ := ctx.Value(AuthUserKey).(*domain.AuthUser)
	return u
}

func Authenticate(tokens ports.TokenService, users ports.UserRepository, settings ports.SettingsRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenStr := ""
			if c, err := r.Cookie("auth_token"); err == nil && c.Value != "" {
				tokenStr = c.Value
			} else if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
				tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
			}

			if tokenStr == "" {
				respond.WriteError(w, http.StatusUnauthorized, "Authentication required")
				return
			}

			userID, err := tokens.Verify(tokenStr)
			if err != nil {
				respond.WriteError(w, http.StatusUnauthorized, "Invalid or expired session")
				return
			}

			u, err := users.GetAuthUserByID(r.Context(), userID)
			if err != nil || u.Active != 1 {
				respond.WriteError(w, http.StatusUnauthorized, "Account inactive or not found")
				return
			}

			if u.GroupID != 1 && !strings.HasPrefix(r.URL.Path, "/api/auth/") {
				if settings.IsMaintenanceMode(r.Context()) {
					respond.WriteJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
						"error":            true,
						"maintenance_mode": true,
						"message":          "System is currently under maintenance",
					})
					return
				}
			}

			ctx := context.WithValue(r.Context(), AuthUserKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := GetAuthUser(r.Context())
		if u == nil || !u.IsAdmin() {
			respond.WriteError(w, http.StatusForbidden, "Access Denied")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireNonClient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := GetAuthUser(r.Context())
		if u == nil || u.IsClient() {
			respond.WriteError(w, http.StatusForbidden, "Access Denied")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdminOrClient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := GetAuthUser(r.Context())
		if u == nil || (!u.IsAdmin() && !u.IsClient()) {
			respond.WriteError(w, http.StatusForbidden, "Access Denied")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequirePermission(settings ports.SettingsRepository, permKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := GetAuthUser(r.Context())
			if u == nil {
				respond.WriteError(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			if u.IsAdmin() || settings.HasPermission(r.Context(), u.GroupID, permKey) {
				next.ServeHTTP(w, r)
				return
			}
			respond.WriteError(w, http.StatusForbidden, "Access Denied")
		})
	}
}


func RequireClientOrPermission(settings ports.SettingsRepository, permKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := GetAuthUser(r.Context())
			if u == nil {
				respond.WriteError(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			if u.IsAdmin() || u.IsClient() || settings.HasPermission(r.Context(), u.GroupID, permKey) {
				next.ServeHTTP(w, r)
				return
			}
			respond.WriteError(w, http.StatusForbidden, "Access Denied")
		})
	}
}

func RequireAnyPermission(settings ports.SettingsRepository, permKeys ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := GetAuthUser(r.Context())
			if u == nil {
				respond.WriteError(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			if u.IsAdmin() {
				next.ServeHTTP(w, r)
				return
			}
			for _, k := range permKeys {
				if settings.HasPermission(r.Context(), u.GroupID, k) {
					next.ServeHTTP(w, r)
					return
				}
			}
			respond.WriteError(w, http.StatusForbidden, "Access Denied")
		})
	}
}

