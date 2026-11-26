package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	portsservice "github.com/dioeng/ecommerce-challenge/internal/ports/service"
)

type ctxKey string

const claimsKey ctxKey = "claims"

func ClaimsFromContext(ctx context.Context) (auth.Claims, bool) {
	c, ok := ctx.Value(claimsKey).(auth.Claims)
	return c, ok
}

func ContextWithClaims(ctx context.Context, claims auth.Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

func Authenticate(tokens portsservice.Token) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get(commons.HeaderAuthorization)
			if !strings.HasPrefix(header, commons.BearerPrefix) {
				commons.WriteAppError(w, commons.ErrMissingBearer)
				return
			}
			claims, err := tokens.Parse(strings.TrimPrefix(header, commons.BearerPrefix))
			if err != nil {
				commons.WriteAppError(w, commons.ErrInvalidToken)
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsFromContext(r.Context())
		if !ok || claims.Role != domain.UserRoleAdmin {
			commons.WriteAppError(w, commons.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
