package postgres

import (
	"context"
	"errors"

	"github.com/cosmic/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepo struct{ db *pgxpool.Pool }

func NewChatRepo(db *pgxpool.Pool) *ChatRepo { return &ChatRepo{db: db} }

func (r *ChatRepo) CreateChat(ctx context.Context, c *domain.Chat) error {
	const q = `
		insert into chats (workspace_id, user_id, folder_id, title, model_hint, pinned)
		values ($1,$2,$3,$4,$5,$6)
		returning id, created_at, updated_at`
	return r.db.QueryRow(ctx, q,
		c.WorkspaceID, c.UserID, c.FolderID, c.Title, nullStr(c.ModelHint), c.Pinned,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *ChatRepo) GetChat(ctx context.Context, workspaceID, id uuid.UUID) (*domain.Chat, error) {
	const q = `
		select id, workspace_id, user_id, folder_id, title, coalesce(model_hint,''), pinned, created_at, updated_at
		from chats where workspace_id = $1 and id = $2 and deleted_at is null`
	var c domain.Chat
	err := r.db.QueryRow(ctx, q, workspaceID, id).Scan(
		&c.ID, &c.WorkspaceID, &c.UserID, &c.FolderID, &c.Title, &c.ModelHint, &c.Pinned, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ChatRepo) ListChats(ctx context.Context, workspaceID uuid.UUID, limit int) ([]domain.Chat, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		select id, workspace_id, user_id, folder_id, title, coalesce(model_hint,''), pinned, created_at, updated_at
		from chats where workspace_id = $1 and deleted_at is null
		order by pinned desc, updated_at desc limit $2`
	rows, err := r.db.Query(ctx, q, workspaceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Chat
	for rows.Next() {
		var c domain.Chat
		if err := rows.Scan(&c.ID, &c.WorkspaceID, &c.UserID, &c.FolderID, &c.Title, &c.ModelHint, &c.Pinned, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *ChatRepo) UpdateChat(ctx context.Context, c *domain.Chat) error {
	const q = `update chats set title=$3, folder_id=$4, pinned=$5, model_hint=$6
	           where workspace_id=$1 and id=$2 and deleted_at is null`
	ct, err := r.db.Exec(ctx, q, c.WorkspaceID, c.ID, c.Title, c.FolderID, c.Pinned, nullStr(c.ModelHint))
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ChatRepo) DeleteChat(ctx context.Context, workspaceID, id uuid.UUID) error {
	ct, err := r.db.Exec(ctx, `update chats set deleted_at = now() where workspace_id=$1 and id=$2`, workspaceID, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ChatRepo) AddMessage(ctx context.Context, m *domain.Message) error {
	const q = `
		insert into messages (chat_id, parent_id, role, content, provider_kind, model)
		values ($1,$2,$3,$4,$5,$6)
		returning id, created_at`
	var pk any
	if m.ProviderKind != "" {
		pk = m.ProviderKind
	}
	if err := r.db.QueryRow(ctx, q, m.ChatID, m.ParentID, m.Role, m.Content, pk, nullStr(m.Model)).
		Scan(&m.ID, &m.CreatedAt); err != nil {
		return err
	}
	_, _ = r.db.Exec(ctx, `update chats set updated_at = now() where id = $1`, m.ChatID)
	return nil
}

func (r *ChatRepo) ListMessages(ctx context.Context, chatID uuid.UUID) ([]domain.Message, error) {
	const q = `
		select id, chat_id, parent_id, role, content, coalesce(provider_kind::text,''), coalesce(model,''), created_at
		from messages where chat_id = $1 order by created_at`
	rows, err := r.db.Query(ctx, q, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Message
	for rows.Next() {
		var m domain.Message
		var pk string
		if err := rows.Scan(&m.ID, &m.ChatID, &m.ParentID, &m.Role, &m.Content, &pk, &m.Model, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.ProviderKind = domain.ProviderKind(pk)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *ChatRepo) RecordUsage(ctx context.Context, u *domain.Usage) error {
	const q = `
		insert into message_usage
			(message_id, workspace_id, provider_kind, model, prompt_tokens, completion_tokens, total_tokens, cost_usd, latency_ms)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	_, err := r.db.Exec(ctx, q,
		u.MessageID, u.WorkspaceID, u.ProviderKind, u.Model,
		u.PromptTokens, u.CompletionTokens, u.TotalTokens, u.CostUSD, u.LatencyMS)
	return err
}
