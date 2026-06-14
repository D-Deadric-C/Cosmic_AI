package usecase

import (
	"context"
	"time"

	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/ai/router"
	"github.com/cosmic/backend/internal/domain"
	"github.com/google/uuid"
)

// ChatEvent is a usecase-level streaming event the transport turns into SSE.
type ChatEvent struct {
	Type  string // meta | delta | usage | done | error
	Meta  *RouteMeta
	Delta string
	Usage *domain.Usage
	MsgID uuid.UUID
	Err   error
}

type RouteMeta struct {
	Provider domain.ProviderKind `json:"provider"`
	Model    string              `json:"model"`
	Reason   string              `json:"route_reason"`
}

type ChatUsecase struct {
	chats     domain.ChatRepository
	providers *ProviderUsecase
	provRepo  domain.ProviderRepository
	router    *router.Router
}

func NewChatUsecase(chats domain.ChatRepository, providers *ProviderUsecase, provRepo domain.ProviderRepository, rt *router.Router) *ChatUsecase {
	return &ChatUsecase{chats: chats, providers: providers, provRepo: provRepo, router: rt}
}

type SendMessageInput struct {
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	ChatID      uuid.UUID
	Content     string
	Mode        router.Mode
	Provider    domain.ProviderKind // manual
	Model       string              // manual
}

// SendMessage persists the user turn, routes to a provider, and streams the
// assistant turn back over the returned channel. The channel closes when done.
func (u *ChatUsecase) SendMessage(ctx context.Context, in SendMessageInput) (<-chan ChatEvent, error) {
	chat, err := u.chats.GetChat(ctx, in.WorkspaceID, in.ChatID)
	if err != nil {
		return nil, err
	}

	userMsg := &domain.Message{ChatID: chat.ID, Role: domain.RoleUser, Content: in.Content}
	if err := u.chats.AddMessage(ctx, userMsg); err != nil {
		return nil, err
	}

	history, err := u.chats.ListMessages(ctx, chat.ID)
	if err != nil {
		return nil, err
	}

	// Build candidate set from enabled providers + their model catalogs.
	enabled, err := u.provRepo.ListEnabled(ctx, in.WorkspaceID)
	if err != nil {
		return nil, err
	}
	var candidates []router.Candidate
	liveByKind := map[domain.ProviderKind]ai.Provider{}
	for i := range enabled {
		p := enabled[i]
		live, berr := u.providers.BuildLive(&p)
		if berr != nil {
			continue
		}
		liveByKind[p.Kind] = live
		for _, m := range ai.Catalog(p.Kind) {
			candidates = append(candidates, router.Candidate{Provider: p.Kind, Model: m})
		}
	}

	decision, err := u.router.Route(router.Request{
		Mode:            in.Mode,
		Provider:        in.Provider,
		Model:           in.Model,
		Prompt:          in.Content,
		EstimatedTokens: estimateTokens(history),
	}, candidates)
	if err != nil {
		return nil, err
	}

	live := liveByKind[decision.Provider]
	if live == nil {
		return nil, domain.ErrUnavailable
	}

	req := ai.ChatRequest{
		Model:    decision.Model,
		Messages: toAIMessages(history),
		Stream:   true,
	}

	stream, err := live.StreamChat(ctx, req)
	if err != nil {
		return nil, err
	}

	out := make(chan ChatEvent, 16)
	go u.pump(ctx, chat, decision, stream, out)
	return out, nil
}

func (u *ChatUsecase) pump(ctx context.Context, chat *domain.Chat, d *router.Decision, stream <-chan ai.StreamChunk, out chan<- ChatEvent) {
	defer close(out)
	start := time.Now()

	out <- ChatEvent{Type: "meta", Meta: &RouteMeta{Provider: d.Provider, Model: d.Model, Reason: d.Reason}}

	var full string
	var usage ai.TokenUsage
	for chunk := range stream {
		if chunk.Err != nil {
			out <- ChatEvent{Type: "error", Err: chunk.Err}
			return
		}
		if chunk.Delta != "" {
			full += chunk.Delta
			out <- ChatEvent{Type: "delta", Delta: chunk.Delta}
		}
		if chunk.Usage != nil {
			usage = *chunk.Usage
		}
		if chunk.Done {
			break
		}
	}

	// Persist assistant message (best-effort; use a detached context so a client
	// disconnect doesn't lose the saved turn).
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	assistant := &domain.Message{
		ChatID:       chat.ID,
		Role:         domain.RoleAssistant,
		Content:      full,
		ProviderKind: d.Provider,
		Model:        d.Model,
	}
	if err := u.chats.AddMessage(saveCtx, assistant); err != nil {
		out <- ChatEvent{Type: "error", Err: err}
		return
	}

	cost := estimateCost(d.Provider, d.Model, usage)
	usageRec := &domain.Usage{
		MessageID:        assistant.ID,
		WorkspaceID:      chat.WorkspaceID,
		ProviderKind:     d.Provider,
		Model:            d.Model,
		PromptTokens:     usage.PromptTokens,
		CompletionTokens: usage.CompletionTokens,
		TotalTokens:      usage.TotalTokens,
		CostUSD:          cost,
		LatencyMS:        int(time.Since(start).Milliseconds()),
	}
	_ = u.chats.RecordUsage(saveCtx, usageRec)

	out <- ChatEvent{Type: "usage", Usage: usageRec}
	out <- ChatEvent{Type: "done", MsgID: assistant.ID}
}

func toAIMessages(history []domain.Message) []ai.Message {
	out := make([]ai.Message, 0, len(history))
	for _, m := range history {
		out = append(out, ai.Message{Role: string(m.Role), Content: m.Content})
	}
	return out
}

// estimateTokens is a cheap heuristic (~4 chars/token) for routing decisions.
func estimateTokens(history []domain.Message) int {
	chars := 0
	for _, m := range history {
		chars += len(m.Content)
	}
	return chars / 4
}

func estimateCost(kind domain.ProviderKind, model string, u ai.TokenUsage) float64 {
	for _, m := range ai.Catalog(kind) {
		if m.ID == model {
			return float64(u.PromptTokens)/1000*m.CostInPer1K +
				float64(u.CompletionTokens)/1000*m.CostOutPer1K
		}
	}
	return 0
}
