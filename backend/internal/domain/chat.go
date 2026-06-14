package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type MessageRole string

const (
	RoleSystem    MessageRole = "system"
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleTool      MessageRole = "tool"
)

type Chat struct {
	ID          uuid.UUID  `json:"id"`
	WorkspaceID uuid.UUID  `json:"workspace_id"`
	UserID      uuid.UUID  `json:"user_id"`
	FolderID    *uuid.UUID `json:"folder_id,omitempty"`
	Title       string     `json:"title"`
	ModelHint   string     `json:"model_hint,omitempty"`
	Pinned      bool       `json:"pinned"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Message struct {
	ID           uuid.UUID    `json:"id"`
	ChatID       uuid.UUID    `json:"chat_id"`
	ParentID     *uuid.UUID   `json:"parent_id,omitempty"`
	Role         MessageRole  `json:"role"`
	Content      string       `json:"content"`
	ProviderKind ProviderKind `json:"provider_kind,omitempty"`
	Model        string       `json:"model,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}

// Usage is the per-message accounting record.
type Usage struct {
	MessageID        uuid.UUID
	WorkspaceID      uuid.UUID
	ProviderKind     ProviderKind
	Model            string
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	CostUSD          float64
	LatencyMS        int
}

type ChatRepository interface {
	CreateChat(ctx context.Context, c *Chat) error
	GetChat(ctx context.Context, workspaceID, id uuid.UUID) (*Chat, error)
	ListChats(ctx context.Context, workspaceID uuid.UUID, limit int) ([]Chat, error)
	UpdateChat(ctx context.Context, c *Chat) error
	DeleteChat(ctx context.Context, workspaceID, id uuid.UUID) error

	AddMessage(ctx context.Context, m *Message) error
	ListMessages(ctx context.Context, chatID uuid.UUID) ([]Message, error)
	RecordUsage(ctx context.Context, u *Usage) error
}
