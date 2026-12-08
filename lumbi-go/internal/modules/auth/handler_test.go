package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

var timestampRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)

// 路由在测试里也挂 /api 前缀，保证错误 body 的 path 与真实样本一致。
func newTestRouter() http.Handler {
	svc := newTestService(newFakeRepo())
	h := NewHandler(svc)
	r := chi.NewRouter()
	r.Route("/api", func(api chi.Router) {
		RegisterRoutes(api, h, RequireAuth(svc))
	})
	return r
}

func request(t *testing.T, h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return out
}

func assertErrorBody(t *testing.T, rec *httptest.ResponseRecorder, status int, message, path string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, status, rec.Body.String())
	}
	body := decode(t, rec)
	if body["statusCode"] != float64(status) {
		t.Fatalf("statusCode = %v", body["statusCode"])
	}
	if body["message"] != message {
		t.Fatalf("message = %v, want %q", body["message"], message)
	}
	if body["path"] != path {
		t.Fatalf("path = %v, want %q", body["path"], path)
	}
	if len(body) != 5 {
		t.Fatalf("error body keys = %v, want exactly 5", body)
	}
	if _, ok := body["timestamp"].(string); !ok || !timestampRE.MatchString(body["timestamp"].(string)) {
		t.Fatalf("timestamp = %v", body["timestamp"])
	}
}

func TestRegisterLoginMeAPI(t *testing.T) {
	h := newTestRouter()

	rec := request(t, h, http.MethodPost, "/api/auth/register",
		`{"username":"asuna","email":"1921859408@qq.com","password":"secret123"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("register status = %d; body=%s", rec.Code, rec.Body.String())
	}
	body := decode(t, rec)
	if len(body) != 2 {
		t.Fatalf("auth response keys = %v, want user+accessToken", body)
	}
	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatalf("user = %v", body["user"])
	}
	for _, key := range []string{"id", "username", "email", "avatar", "status", "createdAt", "updatedAt"} {
		if _, ok := user[key]; !ok {
			t.Fatalf("user missing %q: %v", key, user)
		}
	}
	if _, leaked := user["passwordHash"]; leaked {
		t.Fatal("passwordHash leaked to response")
	}
	if user["avatar"] != nil || user["status"] != "OFFLINE" {
		t.Fatalf("unexpected user defaults: %v", user)
	}
	if !timestampRE.MatchString(user["createdAt"].(string)) {
		t.Fatalf("createdAt = %v", user["createdAt"])
	}

	token, ok := body["accessToken"].(string)
	if !ok || token == "" {
		t.Fatalf("accessToken = %v", body["accessToken"])
	}

	me := request(t, h, http.MethodGet, "/api/auth/me", "", token)
	if me.Code != http.StatusOK {
		t.Fatalf("me status = %d; body=%s", me.Code, me.Body.String())
	}
	if decode(t, me)["email"] != "1921859408@qq.com" {
		t.Fatalf("me body = %s", me.Body.String())
	}
}

func TestAuthErrorResponses(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		path    string
		body    string
		status  int
		message string
	}{
		{
			name: "validation message order", method: http.MethodPost, path: "/api/auth/register",
			body: `{"username":"asuna","email":"bad","password":"123"}`, status: 400,
			message: "email must be an email；password must be longer than or equal to 6 characters",
		},
		{
			name: "duplicate email", method: http.MethodPost, path: "/api/auth/register",
			body: `{"username":"other","email":"dup@example.com","password":"secret123"}`, status: 409,
			message: "该邮箱已被注册",
		},
		{
			name: "wrong password", method: http.MethodPost, path: "/api/auth/login",
			body: `{"email":"nobody@example.com","password":"secret123"}`, status: 401,
			message: "邮箱或密码不正确",
		},
		{
			name: "missing token", method: http.MethodGet, path: "/api/auth/me",
			status: 401, message: "登录已过期，请重新登录",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestRouter()
			if tc.name == "duplicate email" {
				request(t, h, http.MethodPost, "/api/auth/register",
					`{"username":"dup","email":"dup@example.com","password":"secret123"}`, "")
			}
			rec := request(t, h, tc.method, tc.path, tc.body, "")
			assertErrorBody(t, rec, tc.status, tc.message, tc.path)
		})
	}
}

func TestTokenExpiry(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, ServiceConfig{
		Secret: "test-secret-must-be-at-least-32-bytes", BcryptCost: 4,
		TTL: time.Millisecond,
	})
	ctx := context.Background()
	out, err := svc.Register(ctx, RegisterReq{Username: "exp", Email: "exp@example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := svc.ValidateToken(ctx, out.AccessToken); err == nil {
		t.Fatal("expired token should be rejected")
	}
}
