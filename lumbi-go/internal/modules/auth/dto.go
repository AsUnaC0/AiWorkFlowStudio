package auth

import (
	"regexp"
	"strings"
	"time"
)

// RegisterReq / LoginReq 字段与前端 src/types/auth.ts 一一对应。
// Go 的 encoding/json 默认忽略未知字段，对应 NestJS ValidationPipe 的 whitelist:true，
// 千万不要开 DisallowUnknownFields（会把“忽略”变成“报错”）。
type RegisterReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// PublicUser 字段顺序与真实响应一致；额外字段（avatar/status）前端类型没写但页面可能读，不能删。
type PublicUser struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	Email     string  `json:"email"`
	Avatar    *string `json:"avatar"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

type AuthResponse struct {
	User        PublicUser `json:"user"`
	AccessToken string     `json:"accessToken"`
}

var emailRE = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Validate 手工复刻 class-validator 的英文文案与顺序（样本 register-400.json 逐字对齐）。
// 阶段 5 后半段可换成 validator v10，但错误信息必须保持这些字符串。
func (r RegisterReq) Validate() []string {
	var errs []string
	if strings.TrimSpace(r.Username) == "" {
		errs = append(errs, "username should not be empty")
	}
	errs = append(errs, validateEmail(r.Email)...)
	errs = append(errs, validatePassword(r.Password)...)
	return errs
}

func (r LoginReq) Validate() []string {
	var errs []string
	errs = append(errs, validateEmail(r.Email)...)
	if strings.TrimSpace(r.Password) == "" {
		errs = append(errs, "password should not be empty")
	}
	return errs
}

func validateEmail(email string) []string {
	if strings.TrimSpace(email) == "" {
		return []string{"email should not be empty"}
	}
	if !emailRE.MatchString(email) {
		return []string{"email must be an email"}
	}
	return nil
}

func validatePassword(password string) []string {
	if strings.TrimSpace(password) == "" {
		return []string{"password should not be empty"}
	}
	if len(password) < 6 {
		return []string{"password must be longer than or equal to 6 characters"}
	}
	return nil
}

// formatTime 对齐 Prisma 的 Date 序列化：UTC + 毫秒 + Z。
func formatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func toPublicUser(u *User) PublicUser {
	return PublicUser{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Avatar:    u.Avatar,
		Status:    u.Status,
		CreatedAt: formatTime(u.CreatedAt),
		UpdatedAt: formatTime(u.UpdatedAt),
	}
}
