package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/authorization"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
)

type ctxUserKey struct{}

func WithUser(ctx context.Context, user domain.User) context.Context {
	return context.WithValue(ctx, ctxUserKey{}, user)
}

func UserFromContext(ctx context.Context) (domain.User, bool) {
	u, ok := ctx.Value(ctxUserKey{}).(domain.User)
	return u, ok
}

type AuthDeps struct {
	Tokens *service.TokenManager
	Users  interface {
		FindUserByID(ctx context.Context, id string) (domain.User, error)
	}
}

func RequireAuth(deps AuthDeps, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(authz, "Bearer ") {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
		claims, err := deps.Tokens.ParseAccessToken(token)
		if err != nil {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
			return
		}
		user, err := deps.Users.FindUserByID(r.Context(), claims.UserID)
		if err != nil {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
			return
		}
		if user.Status == domain.StatusSuspended {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeAccountSuspended, "Account is suspended."))
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
	})
}

func RequireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFromContext(r.Context())
		if !ok {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
			return
		}
		if !authorization.HasRole(user.Roles, role) {
			httpxerrors.Write(w, r, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "You do not have permission to perform this action."))
			return
		}
		next.ServeHTTP(w, r)
	})
}
