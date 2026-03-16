// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package middleware

import (
	"net/http"
	"strings"

	"shorterner/internal/utils"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type CheckBlackTokenMiddleware struct {
	secret string
	rds    *redis.Redis
}

func NewCheckBlackTokenMiddleware(secret string, rds *redis.Redis) *CheckBlackTokenMiddleware {
	return &CheckBlackTokenMiddleware{
		secret: secret,
		rds:    rds,
	}
}

func (m *CheckBlackTokenMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m.rds == nil {
			next(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if token == "" {
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			return
		}

		jwtToken, err := utils.ParseJwtToken(token, m.secret)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		claims, ok := jwtToken.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "invalid claims", http.StatusUnauthorized)
			return
		}

		jti, ok := claims["jti"].(string)
		if !ok || jti == "" {
			http.Error(w, "invalid jti", http.StatusUnauthorized)
			return
		}

		exists, err := m.rds.ExistsCtx(r.Context(), "auth:blacklist:jti:"+jti)
		if err != nil {
			http.Error(w, "redis error", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "token has been revoked", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
