package auth

import (
	"github.com/go-chi/chi/v5"

	appmw "lumbi-go/internal/shared/middleware"
)

// RegisterRoutes 把三个接口挂到传入的路由组上（调用方决定前缀是 /api）。
// 旧 AuthController 只有 register / login / me 三个方法：
// 登出是前端清 token 的纯本地行为（JWT 无状态），不要擅自加 /logout 改契约。
func RegisterRoutes(r chi.Router, h *Handler, requireAuth appmw.Middleware) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/login", h.Login)

		r.Group(func(r chi.Router) {
			r.Use(requireAuth)
			r.Get("/me", h.Me)
		})
	})
}
