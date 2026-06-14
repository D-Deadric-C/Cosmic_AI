// Package postgres implements domain repositories on top of pgx.
package postgres

import (
	"context"
	"errors"

	"github.com/cosmic/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct{ db *pgxpool.Pool }

func NewUserRepo(db *pgxpool.Pool) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Upsert(ctx context.Context, u *domain.User) error {
	const q = `
		insert into users (id, email, display_name, avatar_url)
		values ($1, $2, $3, $4)
		on conflict (id) do update
		   set email = excluded.email,
		       display_name = coalesce(nullif(excluded.display_name,''), users.display_name),
		       avatar_url = coalesce(nullif(excluded.avatar_url,''), users.avatar_url)
		returning created_at`
	return r.db.QueryRow(ctx, q, u.ID, u.Email, u.DisplayName, u.AvatarURL).Scan(&u.CreatedAt)
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const q = `select id, email, coalesce(display_name,''), coalesce(avatar_url,''), created_at
	           from users where id = $1`
	var u domain.User
	err := r.db.QueryRow(ctx, q, id).Scan(&u.ID, &u.Email, &u.DisplayName, &u.AvatarURL, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) Memberships(ctx context.Context, userID uuid.UUID) ([]domain.Membership, error) {
	const q = `
		select w.id, w.name, m.role
		from workspace_members m
		join workspaces w on w.id = m.workspace_id
		where m.user_id = $1
		order by w.created_at`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Membership
	for rows.Next() {
		var m domain.Membership
		if err := rows.Scan(&m.WorkspaceID, &m.WorkspaceName, &m.Role); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *UserRepo) RoleInWorkspace(ctx context.Context, userID, workspaceID uuid.UUID) (string, error) {
	const q = `select role from workspace_members where user_id = $1 and workspace_id = $2`
	var role string
	err := r.db.QueryRow(ctx, q, userID, workspaceID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrForbidden
	}
	if err != nil {
		return "", err
	}
	return role, nil
}
