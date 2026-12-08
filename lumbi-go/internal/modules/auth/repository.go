package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"lumbi-go/internal/infrastructure/database/sqlc"
)

// PgRepo 是 Repo 的生产实现。它不声明“我实现了 Repo”——接口由消费方 service 定义。
type PgRepo struct {
	q *sqlc.Queries
}

func NewPgRepo(q *sqlc.Queries) *PgRepo {
	return &PgRepo{q: q}
}

func (r *PgRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
	row, err := r.q.FindUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(row.ID, row.Username, row.Email, row.PasswordHash, row.Status, row.Avatar, row.CreatedAt, row.UpdatedAt), nil
}

func (r *PgRepo) FindByUsername(ctx context.Context, username string) (*User, error) {
	row, err := r.q.FindUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(row.ID, row.Username, row.Email, row.PasswordHash, row.Status, row.Avatar, row.CreatedAt, row.UpdatedAt), nil
}

func (r *PgRepo) GetByID(ctx context.Context, id string) (*User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomain(row.ID, row.Username, row.Email, row.PasswordHash, row.Status, row.Avatar, row.CreatedAt, row.UpdatedAt), nil
}

func (r *PgRepo) Create(ctx context.Context, username, email, passwordHash string) (*User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		Username: username, Email: email, PasswordHash: passwordHash,
	})
	if err != nil {
		// 服务层已查过重，但并发注册仍可能撞唯一约束——这是 P2002 的 Go 版。
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if strings.Contains(pgErr.ConstraintName, "email") {
				return nil, ErrEmailTaken
			}
			if strings.Contains(pgErr.ConstraintName, "username") {
				return nil, ErrUsernameTaken
			}
		}
		return nil, err
	}
	return toDomain(row.ID, row.Username, row.Email, row.PasswordHash, row.Status, row.Avatar, row.CreatedAt, row.UpdatedAt), nil
}

// sqlc 生成类型 → 领域模型：pgtype.Text / Timestamptz 不允许漏到上层。
func toDomain(id, username, email, passwordHash, status string, avatar pgtype.Text, createdAt, updatedAt pgtype.Timestamptz) *User {
	u := &User{
		ID: id, Username: username, Email: email, PasswordHash: passwordHash,
		Status: status, CreatedAt: createdAt.Time, UpdatedAt: updatedAt.Time,
	}
	if avatar.Valid {
		v := avatar.String
		u.Avatar = &v
	}
	return u
}
