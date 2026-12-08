package auth

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// fakeRepo 证明“接口定义在消费方”有价值：service 单测完全不连数据库。
type fakeRepo struct {
	users      map[string]*User
	byEmail    map[string]string
	byUsername map[string]string
	seq        int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:      make(map[string]*User),
		byEmail:    make(map[string]string),
		byUsername: make(map[string]string),
	}
}

func (f *fakeRepo) FindByEmail(_ context.Context, email string) (*User, error) {
	id, ok := f.byEmail[email]
	if !ok {
		return nil, ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeRepo) FindByUsername(_ context.Context, username string) (*User, error) {
	id, ok := f.byUsername[username]
	if !ok {
		return nil, ErrNotFound
	}
	return f.users[id], nil
}

func (f *fakeRepo) GetByID(_ context.Context, id string) (*User, error) {
	u, ok := f.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

func (f *fakeRepo) Create(_ context.Context, username, email, passwordHash string) (*User, error) {
	if _, ok := f.byEmail[email]; ok {
		return nil, ErrEmailTaken
	}
	if _, ok := f.byUsername[username]; ok {
		return nil, ErrUsernameTaken
	}
	f.seq++
	id := fmt.Sprintf("u-%d", f.seq)
	now := time.Date(2026, 10, 13, 2, 57, 8, 860000000, time.UTC)
	u := &User{
		ID: id, Username: username, Email: email, PasswordHash: passwordHash,
		Avatar: nil, Status: "OFFLINE", CreatedAt: now, UpdatedAt: now,
	}
	f.users[id] = u
	f.byEmail[email] = id
	f.byUsername[username] = id
	return u, nil
}

func newTestService(repo Repo) *Service {
	return NewService(repo, ServiceConfig{
		Secret:     "test-secret-must-be-at-least-32-bytes",
		BcryptCost: 4, // 测试降 cost 加速；生产固定 10
		TTL:        time.Hour,
	})
}

func TestRegisterAndLogin(t *testing.T) {
	svc := newTestService(newFakeRepo())
	ctx := context.Background()

	created, err := svc.Register(ctx, RegisterReq{Username: "asuna", Email: "a@example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if created.AccessToken == "" || created.User.ID == "" || created.User.Status != "OFFLINE" {
		t.Fatalf("unexpected auth result: %+v", created)
	}
	if created.User.CreatedAt != "2026-10-13T02:57:08.860Z" {
		t.Fatalf("timestamp format: %s", created.User.CreatedAt)
	}

	logged, err := svc.Login(ctx, LoginReq{Email: "a@example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if logged.User.ID != created.User.ID {
		t.Fatalf("user id mismatch: %s vs %s", logged.User.ID, created.User.ID)
	}

	principal, err := svc.ValidateToken(ctx, logged.AccessToken)
	if err != nil || principal.ID != created.User.ID || principal.Email != "a@example.com" {
		t.Fatalf("validate token: %+v, err=%v", principal, err)
	}
	if _, err := svc.ValidateToken(ctx, logged.AccessToken+"x"); err == nil {
		t.Fatal("tampered token should be rejected")
	}
}

func TestServiceErrors(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(*Service)
		run    func(*Service) error
		expect error
	}{
		{
			name: "duplicate email",
			setup: func(s *Service) {
				_, _ = s.Register(context.Background(), RegisterReq{Username: "u1", Email: "dup@example.com", Password: "secret123"})
			},
			run: func(s *Service) error {
				_, err := s.Register(context.Background(), RegisterReq{Username: "u2", Email: "dup@example.com", Password: "secret123"})
				return err
			},
			expect: ErrEmailTaken,
		},
		{
			name: "duplicate username",
			setup: func(s *Service) {
				_, _ = s.Register(context.Background(), RegisterReq{Username: "dup", Email: "one@example.com", Password: "secret123"})
			},
			run: func(s *Service) error {
				_, err := s.Register(context.Background(), RegisterReq{Username: "dup", Email: "two@example.com", Password: "secret123"})
				return err
			},
			expect: ErrUsernameTaken,
		},
		{
			name: "wrong password",
			setup: func(s *Service) {
				_, _ = s.Register(context.Background(), RegisterReq{Username: "u3", Email: "pw@example.com", Password: "secret123"})
			},
			run: func(s *Service) error {
				_, err := s.Login(context.Background(), LoginReq{Email: "pw@example.com", Password: "wrongpass"})
				return err
			},
			expect: ErrBadCredentials,
		},
		{
			name:  "unknown email",
			setup: func(*Service) {},
			run: func(s *Service) error {
				_, err := s.Login(context.Background(), LoginReq{Email: "nobody@example.com", Password: "secret123"})
				return err
			},
			expect: ErrBadCredentials,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestService(newFakeRepo())
			tc.setup(svc)
			if err := tc.run(svc); err != tc.expect {
				t.Fatalf("got %v, want %v", err, tc.expect)
			}
		})
	}
}
