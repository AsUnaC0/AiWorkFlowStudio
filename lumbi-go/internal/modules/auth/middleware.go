package auth

import (
	"context"
	"net/http"
	"strings"

	"lumbi-go/internal/shared/apperr"
	appmw "lumbi-go/internal/shared/middleware"
)

type ctxKey int

const principalKey ctxKey = iota

// PrincipalFrom 供 handler / service 读取当前用户；用私有类型 key，不用裸 string。
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

// RequireAuth 对应旧 JwtAuthGuard + JwtStrategy：
//  1. 从 Authorization: Bearer <token> 取 token；
//  2. 验签名与过期；
//  3. 回查用户，确认账号还在；
//  4. 把 {id,email,username} 注入 context。
//
// 401 的错误文案由 apperr.Write 按路径统一重写，和前端的静默跳转逻辑对齐。
func RequireAuth(svc *Service) appmw.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				apperr.Write(w, r, apperr.New(http.StatusUnauthorized, "UNAUTHORIZED", "登录已过期，请重新登录"))
				return
			}

			principal, err := svc.ValidateToken(r.Context(), strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
			if err != nil {
				apperr.Write(w, r, apperr.New(http.StatusUnauthorized, "UNAUTHORIZED", "登录已过期，请重新登录"))
				return
			}

			ctx := context.WithValue(r.Context(), principalKey, *principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
