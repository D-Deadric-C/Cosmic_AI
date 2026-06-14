// Package ai defines the unified provider abstraction and shared AI types.
package ai

import (
	"context"

	"github.com/cosmic/backend/internal/domain"
)

// Message is a provider-agnostic chat message.
type Message struct {
	Role    string `json:"role"` // system|user|assistant|tool
	Content string `json:"content"`
}

// ChatRequest is the normalized request sent to any provider.
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float32   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
	Stream      bool      `json:"stream"`
}

// StreamChunk is one streamed event from a provider.
type StreamChunk struct {
	Delta string // incremental text
	Done  bool   // final chunk
	Usage *TokenUsage
	Err   error
}

type TokenUsage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// ChatResponse is a complete (non-streamed) response.
type ChatResponse struct {
	Content string
	Usage   TokenUsage
}

// SpeedTier classifies latency/throughput for routing.
type SpeedTier int

const (
	SpeedStandard SpeedTier = iota
	SpeedFast
	SpeedFastest
)

// ModelInfo carries capabilities used by the router's scoring.
type ModelInfo struct {
	ID            string             `json:"id"`
	Provider      domain.ProviderKind `json:"provider"`
	Family        string             `json:"family"`
	ContextWindow int                `json:"context_window"`
	SupportsTools bool               `json:"supports_tools"`
	SupportsVision bool              `json:"supports_vision"`
	CostInPer1K   float64            `json:"cost_in_per_1k"`
	CostOutPer1K  float64            `json:"cost_out_per_1k"`
	Speed         SpeedTier          `json:"speed"`
	Strengths     []string           `json:"strengths"` // coding, research, long_context, ...
}

// Provider is the single interface every AI backend implements.
type Provider interface {
	Kind() domain.ProviderKind
	Models(ctx context.Context) ([]ModelInfo, error)
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
	Health(ctx context.Context) error
}
