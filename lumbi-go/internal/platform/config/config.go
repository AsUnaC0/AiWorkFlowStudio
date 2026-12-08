// Package config 只做一件事：把环境变量映射成强类型配置。
//
// 设计约束（计划 §3.2 / §7）：
//   - 不用 Viper：它有全局状态，测试难；
//   - 不用 init() 读 IO：装配顺序必须可控；
//   - 不在这里连数据库/Redis，只描述“连什么”，连接由 platform 层负责。
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config 是所有启动参数的唯一来源。后续阶段加配置时，加字段 + 加默认值即可，
// 不要在各模块内部直接 os.Getenv（会造成配置散落、测试无法覆盖）。
type Config struct {
	Env      string
	Addr     string
	LogLevel slog.Level

	DatabaseURL string
	RedisAddr   string

	// 阶段 5：JWT 密钥必须 >= 32 字节；bcrypt cost 必须对齐旧项目。
	JWTSecret string
	// 旧项目 JwtService 默认 7 天（样本 iat/exp 相差 604800 秒），照抄。
	JWTTTL time.Duration
	// 旧 auth.service.ts 写死 bcrypt.hash(password, 10)。
	BcryptCost int

	// 阶段 11：沿用旧项目的 MCP stdio 白名单语义，不重新设计。
	MCPStdioAllowedCommands string
}

// MustLoad 在配置非法时直接 panic：启动期失败要“炸得响”，
// 比服务起来后每个请求都失败更容易发现。
func MustLoad() Config {
	level := slog.LevelInfo
	if raw := os.Getenv("LOG_LEVEL"); raw != "" {
		if err := level.UnmarshalText([]byte(raw)); err != nil {
			panic(fmt.Errorf("config: 非法 LOG_LEVEL %q: %w", raw, err))
		}
	}

	secret := env("JWT_SECRET", "")
	if len(secret) < 32 {
		panic("config: JWT_SECRET 必须至少 32 字节（登录注册模块依赖它签发 token）")
	}

	ttl, err := time.ParseDuration(env("JWT_TTL", "168h"))
	if err != nil {
		panic(fmt.Errorf("config: 非法 JWT_TTL: %w", err))
	}
	cost := envInt("BCRYPT_COST", 10)
	if cost < 4 || cost > 31 {
		panic(fmt.Errorf("config: BCRYPT_COST=%d 超出 bcrypt 允许范围（4..31）", cost))
	}

	return Config{
		Env:      env("APP_ENV", "dev"),
		Addr:     env("API_ADDR", ":8080"),
		LogLevel: level,

		DatabaseURL: env("DATABASE_URL", ""),
		RedisAddr:   env("REDIS_ADDR", "localhost:6379"),

		JWTSecret:  secret,
		JWTTTL:     ttl,
		BcryptCost: cost,

		MCPStdioAllowedCommands: env("MCP_STDIO_ALLOWED_COMMANDS", ""),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		panic(fmt.Errorf("config: %s 必须是整数: %w", key, err))
	}
	return v
}
