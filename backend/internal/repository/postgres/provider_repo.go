package postgres

import (
	"context"
	"errors"

	"github.com/cosmic/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProviderRepo struct{ db *pgxpool.Pool }

func NewProviderRepo(db *pgxpool.Pool) *ProviderRepo { return &ProviderRepo{db: db} }

func (r *ProviderRepo) Create(ctx context.Context, p *domain.Provider) error {
	const q = `
		insert into providers
			(workspace_id, kind, label, api_key_ciphertext, api_key_nonce, api_key_masked, base_url, enabled, status)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		returning id, created_at`
	return r.db.QueryRow(ctx, q,
		p.WorkspaceID, p.Kind, p.Label, p.KeyCiphertext, p.KeyNonce, p.APIKeyMasked,
		nullStr(p.BaseURL), p.Enabled, p.Status,
	).Scan(&p.ID, &p.CreatedAt)
}

func (r *ProviderRepo) Update(ctx context.Context, p *domain.Provider) error {
	const q = `
		update providers
		   set label = $3, enabled = $4, status = $5, base_url = $6,
		       last_tested_at = $7
		 where workspace_id = $1 and id = $2`
	ct, err := r.db.Exec(ctx, q, p.WorkspaceID, p.ID, p.Label, p.Enabled, p.Status, nullStr(p.BaseURL), p.LastTestedAt)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProviderRepo) Delete(ctx context.Context, workspaceID, id uuid.UUID) error {
	ct, err := r.db.Exec(ctx, `delete from providers where workspace_id = $1 and id = $2`, workspaceID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProviderRepo) GetByID(ctx context.Context, workspaceID, id uuid.UUID) (*domain.Provider, error) {
	const q = `
		select id, workspace_id, kind, label,
		       api_key_ciphertext, api_key_nonce, coalesce(api_key_masked,''),
		       coalesce(base_url,''), enabled, status, last_tested_at, created_at
		from providers where workspace_id = $1 and id = $2`
	return scanProvider(r.db.QueryRow(ctx, q, workspaceID, id))
}

func (r *ProviderRepo) List(ctx context.Context, workspaceID uuid.UUID) ([]domain.Provider, error) {
	return r.list(ctx, workspaceID, false)
}

func (r *ProviderRepo) ListEnabled(ctx context.Context, workspaceID uuid.UUID) ([]domain.Provider, error) {
	return r.list(ctx, workspaceID, true)
}

func (r *ProviderRepo) list(ctx context.Context, workspaceID uuid.UUID, onlyEnabled bool) ([]domain.Provider, error) {
	q := `
		select id, workspace_id, kind, label,
		       api_key_ciphertext, api_key_nonce, coalesce(api_key_masked,''),
		       coalesce(base_url,''), enabled, status, last_tested_at, created_at
		from providers where workspace_id = $1`
	if onlyEnabled {
		q += ` and enabled = true`
	}
	q += ` order by created_at`
	rows, err := r.db.Query(ctx, q, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Provider
	for rows.Next() {
		p, err := scanProviderRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProvider(row pgx.Row) (*domain.Provider, error) {
	p, err := scanProviderRows(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return p, err
}

func scanProviderRows(s rowScanner) (*domain.Provider, error) {
	var p domain.Provider
	if err := s.Scan(
		&p.ID, &p.WorkspaceID, &p.Kind, &p.Label,
		&p.KeyCiphertext, &p.KeyNonce, &p.APIKeyMasked,
		&p.BaseURL, &p.Enabled, &p.Status, &p.LastTestedAt, &p.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &p, nil
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
