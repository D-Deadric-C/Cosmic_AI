package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ProviderKind enumerates supported AI providers.
type ProviderKind string

const (
	ProviderOpenAI     ProviderKind = "openai"
	ProviderAnthropic  ProviderKind = "anthropic"
	ProviderGemini     ProviderKind = "gemini"
	ProviderGrok       ProviderKind = "grok"
	ProviderDeepSeek   ProviderKind = "deepseek"
	ProviderOpenRouter ProviderKind = "openrouter"
	ProviderOllama     ProviderKind = "ollama"
)

// Provider is a configured, possibly BYO-key, AI provider for a workspace.
// The plaintext API key never lives on this struct outside the vault boundary.
type Provider struct {
	ID           uuid.UUID    `json:"id"`
	WorkspaceID  uuid.UUID    `json:"workspace_id"`
	Kind         ProviderKind `json:"kind"`
	Label        string       `json:"label"`
	APIKeyMasked string       `json:"api_key_masked"`
	BaseURL      string       `json:"base_url,omitempty"`
	Enabled      bool         `json:"enabled"`
	Status       string       `json:"status"`
	LastTestedAt *time.Time   `json:"last_tested_at,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`

	// Encrypted material — never serialized to JSON.
	KeyCiphertext []byte `json:"-"`
	KeyNonce      []byte `json:"-"`
}

type ProviderRepository interface {
	Create(ctx context.Context, p *Provider) error
	Update(ctx context.Context, p *Provider) error
	Delete(ctx context.Context, workspaceID, id uuid.UUID) error
	GetByID(ctx context.Context, workspaceID, id uuid.UUID) (*Provider, error)
	List(ctx context.Context, workspaceID uuid.UUID) ([]Provider, error)
	// ListEnabled returns enabled providers (used by the AI router).
	ListEnabled(ctx context.Context, workspaceID uuid.UUID) ([]Provider, error)
}
