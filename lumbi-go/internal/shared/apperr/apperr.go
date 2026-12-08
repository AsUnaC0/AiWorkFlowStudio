// Package apperr 定义统一错误类型与 HTTP 映射。
//
// 对应旧代码：src/common/filters/all-exceptions.filter.ts（计划 §7.4）。
// 成功响应是裸 JSON；错误响应必须是：
//
//	{"statusCode":400,"error":"Bad Request","message":"邮箱已被注册","path":"...","timestamp":"..."}
//
// 校验错误的 message 是“；”join 后的字符串，不是数组。
// 未知异常统一文案，绝不把堆栈或内部错误返回给前端。
package apperr

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Error 是业务层往上抛的标准错误；Code 只用于内部日志/排查，不出现在响应里。
type Error struct {
	Status  int
	Code    string
	Message string
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func (e *Error) Error() string { return e.Message }

type errorBody struct {
	StatusCode int    `json:"statusCode"`
	Error      string `json:"error"`
	Message    string `json:"message"`
	Path       string `json:"path"`
	Timestamp  string `json:"timestamp"`
}

// Write 把任意 error 序列化成前端预期的形状。
// 用法：handler 只负责调用它，不要自己拼错误 JSON（避免 147 个接口长成 147 种格式）。
func Write(w http.ResponseWriter, r *http.Request, err error) {
	var ae *Error
	if !errors.As(err, &ae) || ae == nil {
		ae = New(http.StatusInternalServerError, "INTERNAL", "服务器内部错误，请稍后重试或联系管理员")
	}

	message := ae.Message
	// 对齐旧项目的 AllExceptionsFilter：所有 401 都重写文案，
	// 登录接口固定「邮箱或密码不正确」，其余接口固定「登录已过期，请重新登录」。
	// 前端 request.ts 对登录 401 内联展示、对其他 401 跳登录页，文案错了会串味。
	if ae.Status == http.StatusUnauthorized {
		if strings.Contains(r.URL.Path, "/auth/login") {
			message = "邮箱或密码不正确"
		} else {
			message = "登录已过期，请重新登录"
		}
	}

	body := errorBody{
		StatusCode: ae.Status,
		Error:      http.StatusText(ae.Status),
		Message:    message,
		Path:       r.URL.Path,
		Timestamp:  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(ae.Status)
	_ = json.NewEncoder(w).Encode(body)
}
