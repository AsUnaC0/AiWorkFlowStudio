package auth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// 业务错误用哨兵值，handler 负责映射成 HTTP 状态码。
// service 层不 import net/http / apperr，保持分层单向依赖。
var (
	ErrNotFound       = errors.New("user not found")
	ErrBadCredentials = errors.New("邮箱或密码不正确")
	ErrEmailTaken     = errors.New("该邮箱已被注册")
	ErrUsernameTaken  = errors.New("该用户名已被占用")
	ErrUserMissing    = errors.New("用户不存在，请重新登录")
)

// Repo 定义在消费方（service），不在 repository.go 里声明“我实现了谁”。
// 只有需要 mock 单测与多实现（pgx / 内存）才建这个接口，符合计划 §3.3。
type Repo interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	Create(ctx context.Context, username, email, passwordHash string) (*User, error)
}

type ServiceConfig struct {
	Secret     string
	BcryptCost int
	TTL        time.Duration
}

type Service struct {
	repo   Repo
	secret []byte
	cost   int
	ttl    time.Duration
}

func NewService(repo Repo, cfg ServiceConfig) *Service {
	cost := cfg.BcryptCost
	if cost == 0 {
		cost = 10 // 旧 auth.service.ts 写死 bcrypt.hash(password, 10)
	}
	ttl := cfg.TTL
	if ttl == 0 {
		ttl = 168 * time.Hour // 旧 JWT 默认 7 天
	}
	return &Service{repo: repo, secret: []byte(cfg.Secret), cost: cost, ttl: ttl}
}

// Register 先查重再写库。旧实现只建 User，不建 Workspace——不要“顺手补上”，
// 那会让前端拿到的响应层级与样本不一致。
func (s *Service) Register(ctx context.Context, req RegisterReq) (*AuthResponse, error) {
	if _, err := s.repo.FindByEmail(ctx, req.Email); err == nil {
		return nil, ErrEmailTaken
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	if _, err := s.repo.FindByUsername(ctx, req.Username); err == nil {
		return nil, ErrUsernameTaken
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.cost)
	if err != nil {
		return nil, err
	}
	user, err := s.repo.Create(ctx, req.Username, req.Email, string(hash))
	if err != nil {
		return nil, err
	}
	return s.buildAuthResult(user)
}

func (s *Service) Login(ctx context.Context, req LoginReq) (*AuthResponse, error) {
	user, err := s.repo.FindByEmail(ctx, req.Email)
	if errors.Is(err, ErrNotFound) {
		return nil, ErrBadCredentials
	}
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrBadCredentials
	}
	return s.buildAuthResult(user)
}

// GetMe 与旧 AuthService.getMe 一致：按 token 的 sub 回查库，查不到算未登录。
func (s *Service) GetMe(ctx context.Context, id string) (*PublicUser, error) {
	user, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return nil, ErrUserMissing
	}
	if err != nil {
		return nil, err
	}
	public := toPublicUser(user)
	return &public, nil
}

type tokenClaims struct {
	jwt.RegisteredClaims
	Email    string `json:"email"`
	Username string `json:"username"`
}

// buildAuthResult 的 JWT 载荷与旧 JwtService 一致：sub / email / username + iat / exp。
func (s *Service) buildAuthResult(u *User) (*AuthResponse, error) {
	now := time.Now()
	claims := tokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
		Email:    u.Email,
		Username: u.Username,
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return nil, err
	}
	public := toPublicUser(u)
	return &AuthResponse{User: public, AccessToken: token}, nil
}

// ValidateToken 先验签名/过期，再回查用户（对应 JwtStrategy.validate）。
// 固定 HS256 算法集，禁 none；不回查用户就让“已删除用户”的旧 token 还能用。
func (s *Service) ValidateToken(ctx context.Context, raw string) (*Principal, error) {
	claims := &tokenClaims{}
	parsed, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid || claims.Subject == "" {
		return nil, ErrBadCredentials
	}

	user, err := s.repo.GetByID(ctx, claims.Subject)
	if err != nil {
		return nil, ErrBadCredentials
	}
	return &Principal{ID: user.ID, Email: user.Email, Username: user.Username}, nil
}
