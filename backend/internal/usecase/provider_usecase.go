// Package usecase contains application business rules (orchestration).
package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/ai/factory"
	"github.com/cosmic/backend/internal/domain"
	"github.com/cosmic/backend/internal/security"
	"github.com/google/uuid"
)

// ProviderUsecase manages BYO provider keys (encrypt, test, enable/disable).
type ProviderUsecase struct {
	repo  domain.ProviderRepository
	vault *security.Vault
}

func NewProviderUsecase(repo domain.ProviderRepository, vault *security.Vault) *ProviderUsecase {
	return &ProviderUsecase{repo: repo, vault: vault}
}

type AddProviderInput struct {
	WorkspaceID uuid.UUID
	Kind        domain.ProviderKind
	Label       string
	APIKey      string
	BaseURL     string
}

func (u *ProviderUsecase) Add(ctx context.Context, in AddProviderInput) (*domain.Provider, error) {
	if in.Label == "" {
		in.Label = string(in.Kind)
	}
	p := &domain.Provider{
		WorkspaceID: in.WorkspaceID,
		Kind:        in.Kind,
		Label:       in.Label,
		BaseURL:     in.BaseURL,
		Enabled:     true,
		Status:      "unknown",
	}

	// Ollama is keyless; everything else requires a key we encrypt at rest.
	if in.Kind != domain.ProviderOllama {
		if strings.TrimSpace(in.APIKey) == "" {
			return nil, fmt.Errorf("%w: api_key required for %s", domain.ErrValidation, in.Kind)
		}
		ct, nonce, err := u.vault.Encrypt([]byte(in.APIKey))
		if err != nil {
			return nil, err
		}
		p.KeyCiphertext = ct
		p.KeyNonce = nonce
		p.APIKeyMasked = security.Mask(in.APIKey)
	}

	if err := u.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *ProviderUsecase) List(ctx context.Context, workspaceID uuid.UUID) ([]domain.Provider, error) {
	return u.repo.List(ctx, workspaceID)
}

func (u *ProviderUsecase) SetEnabled(ctx context.Context, workspaceID, id uuid.UUID, enabled bool) (*domain.Provider, error) {
	p, err := u.repo.GetByID(ctx, workspaceID, id)
	if err != nil {
		return nil, err
	}
	p.Enabled = enabled
	if err := u.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *ProviderUsecase) Delete(ctx context.Context, workspaceID, id uuid.UUID) error {
	return u.repo.Delete(ctx, workspaceID, id)
}

// Test performs a live connectivity/auth check and persists the status.
func (u *ProviderUsecase) Test(ctx context.Context, workspaceID, id uuid.UUID) (string, error) {
	p, err := u.repo.GetByID(ctx, workspaceID, id)
	if err != nil {
		return "", err
	}
	key, err := u.decrypt(p)
	if err != nil {
		return "", err
	}

	live := factory.Build(p.Kind, key, p.BaseURL)
	if live == nil {
		return "", fmt.Errorf("%w: unsupported provider", domain.ErrValidation)
	}

	status := "healthy"
	if err := live.Health(ctx); err != nil {
		status = "error"
	}
	now := time.Now()
	p.Status = status
	p.LastTestedAt = &now
	if uerr := u.repo.Update(ctx, p); uerr != nil {
		return status, uerr
	}
	return status, nil
}

// decrypt returns the plaintext key for a provider (empty for keyless Ollama).
func (u *ProviderUsecase) decrypt(p *domain.Provider) (string, error) {
	if p.Kind == domain.ProviderOllama || len(p.KeyCiphertext) == 0 {
		return "", nil
	}
	plain, err := u.vault.Decrypt(p.KeyCiphertext, p.KeyNonce)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// BuildLive returns a ready-to-use ai.Provider for a stored provider.
func (u *ProviderUsecase) BuildLive(p *domain.Provider) (ai.Provider, error) {
	key, err := u.decrypt(p)
	if err != nil {
		return nil, err
	}
	live := factory.Build(p.Kind, key, p.BaseURL)
	if live == nil {
		return nil, fmt.Errorf("%w: unsupported provider %s", domain.ErrValidation, p.Kind)
	}
	return live, nil
}
