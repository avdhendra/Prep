package auth

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGRepo struct{ db *pgxpool.Pool }

func NewPGRepo(db *pgxpool.Pool) *PGRepo { return &PGRepo{db: db} }

func (r *PGRepo) CreateUser(ctx context.Context, u *User) error {
	_, err := r.db.Exec(ctx, `INSERT INTO users (id, tenant_id, email, password_hash, created_at, disabled)
		VALUES ($1,$2,$3,$4,$5,$6)`, u.ID, u.TenantID, u.Email, u.PasswordHash, u.CreatedAt, u.Disabled)
	return err
}

func (r *PGRepo) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	row := r.db.QueryRow(ctx, `SELECT id, tenant_id, email, password_hash, created_at, disabled FROM users WHERE email=$1`, email)
	u := &User{}
	if err := row.Scan(&u.ID, &u.TenantID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.Disabled); err != nil { return nil, err }
	return u, nil
}

func (r *PGRepo) CreateSession(ctx context.Context, s *Session) error {
	_, err := r.db.Exec(ctx, `INSERT INTO sessions (id, user_id, refresh_token, expires_at) VALUES ($1,$2,$3,$4)`, s.ID, s.UserID, s.RefreshToken, s.ExpiresAt)
	return err
}
