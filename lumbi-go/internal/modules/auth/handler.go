package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"lumbi-go/internal/shared/apperr"
)

// Handler 只做四件事：解析请求 → 参数校验 → 调 service → 序列化/错误映射。
// 任何业务判断（查重、密码比较、token 签发）都不在这里。
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.Write(w, r, apperr.New(http.StatusBadRequest, "BAD_REQUEST", "请求参数格式不正确"))
		return
	}
	if msgs := req.Validate(); len(msgs) > 0 {
		apperr.Write(w, r, apperr.New(http.StatusBadRequest, "BAD_REQUEST", strings.Join(msgs, "；")))
		return
	}

	out, err := h.svc.Register(r.Context(), req)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.Write(w, r, apperr.New(http.StatusBadRequest, "BAD_REQUEST", "请求参数格式不正确"))
		return
	}
	if msgs := req.Validate(); len(msgs) > 0 {
		apperr.Write(w, r, apperr.New(http.StatusBadRequest, "BAD_REQUEST", strings.Join(msgs, "；")))
		return
	}

	out, err := h.svc.Login(r.Context(), req)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFrom(r.Context())
	if !ok {
		apperr.Write(w, r, apperr.New(http.StatusUnauthorized, "UNAUTHORIZED", "登录已过期，请重新登录"))
		return
	}
	out, err := h.svc.GetMe(r.Context(), principal.ID)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrBadCredentials), errors.Is(err, ErrUserMissing):
		apperr.Write(w, r, apperr.New(http.StatusUnauthorized, "UNAUTHORIZED", err.Error()))
	case errors.Is(err, ErrEmailTaken), errors.Is(err, ErrUsernameTaken):
		apperr.Write(w, r, apperr.New(http.StatusConflict, "CONFLICT", err.Error()))
	default:
		// 未知错误统一 500，不泄露堆栈（apperr.Write 会换成安全文案）。
		apperr.Write(w, r, err)
	}
}

// 成功响应是裸 JSON：不要包 {code,message,data}，前端 axios 直接用 response.data。
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
