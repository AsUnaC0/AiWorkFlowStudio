// Package auth 实现登录注册模块。
//
// 对应旧代码：backend/dist/src/auth/{auth.controller,auth.service,jwt.strategy}.js。
// 契约以 backend/testdata/samples/auth/*.json 为准：成功是裸 JSON，
// 错误是 {statusCode,error,message,path,timestamp}。
package auth

import "time"

// User 是领域模型：不带 json / db tag，跨模块传递只传它。
// 注意 passwordHash 只在仓库与 service 内部流转，绝不能进 DTO。
type User struct {
	ID           string
	Username     string
	Email        string
	PasswordHash string
	Avatar       *string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Principal 是 JWT 校验通过后放进 context 的当前用户。
// 旧 JwtStrategy.validate 从库里回查用户，只保留 id/email/username 三项——照做。
type Principal struct {
	ID       string
	Email    string
	Username string
}
