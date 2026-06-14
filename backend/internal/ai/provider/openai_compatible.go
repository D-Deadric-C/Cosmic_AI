// Package provider contains concrete AI provider implementations.
package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/domain"
)

// OpenAICompatible implements ai.Provider for any backend that speaks the
// OpenAI Chat Completions API: OpenAI, DeepSeek, Grok (xAI), OpenRouter, and
// Gemini's OpenAI-compatible endpoint.
type OpenAICompatible struct {
	kind    domain.ProviderKind
	apiKey  string
	baseURL string
	models  []ai.ModelInfo
	http    *http.Client
}

func NewOpenAICompatible(kind domain.ProviderKind, apiKey, baseURL string, models []ai.ModelInfo) *OpenAICompatible {
	return &OpenAICompatible{
		kind:    kind,
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		models:  models,
		http:    &http.Client{Timeout: 5 * time.Minute},
	}
}

func (p *OpenAICompatible) Kind() domain.ProviderKind { return p.kind }

func (p *OpenAICompatible) Models(_ context.Context) ([]ai.ModelInfo, error) {
	return p.models, nil
}

type ocChatRequest struct {
	Model       string       `json:"model"`
	Messages    []ai.Message `json:"messages"`
	Temperature float32      `json:"temperature,omitempty"`
	MaxTokens   int          `json:"max_tokens,omitempty"`
	Stream      bool         `json:"stream"`
	StreamOpts  *struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options,omitempty"`
}

func (p *OpenAICompatible) buildRequest(ctx context.Context, req ai.ChatRequest, stream bool) (*http.Request, error) {
	body := ocChatRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      stream,
	}
	if stream {
		body.StreamOpts = &struct {
			IncludeUsage bool `json:"include_usage"`
		}{IncludeUsage: true}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	return httpReq, nil
}

func (p *OpenAICompatible) Chat(ctx context.Context, req ai.ChatRequest) (*ai.ChatResponse, error) {
	httpReq, err := p.buildRequest(ctx, req, false)
	if err != nil {
		return nil, err
	}
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, providerHTTPError(p.kind, resp)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	out := &ai.ChatResponse{Usage: ai.TokenUsage{
		PromptTokens:     parsed.Usage.PromptTokens,
		CompletionTokens: parsed.Usage.CompletionTokens,
		TotalTokens:      parsed.Usage.TotalTokens,
	}}
	if len(parsed.Choices) > 0 {
		out.Content = parsed.Choices[0].Message.Content
	}
	return out, nil
}

func (p *OpenAICompatible) StreamChat(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	httpReq, err := p.buildRequest(ctx, req, true)
	if err != nil {
		return nil, err
	}
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, providerHTTPError(p.kind, resp)
	}

	out := make(chan ai.StreamChunk)
	go func() {
		defer resp.Body.Close()
		defer close(out)

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "[DONE]" {
				out <- ai.StreamChunk{Done: true}
				return
			}
			var ev struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
				Usage *struct {
					PromptTokens     int `json:"prompt_tokens"`
					CompletionTokens int `json:"completion_tokens"`
					TotalTokens      int `json:"total_tokens"`
				} `json:"usage"`
			}
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				continue // ignore keep-alives / malformed partials
			}
			if len(ev.Choices) > 0 && ev.Choices[0].Delta.Content != "" {
				select {
				case out <- ai.StreamChunk{Delta: ev.Choices[0].Delta.Content}:
				case <-ctx.Done():
					return
				}
			}
			if ev.Usage != nil {
				out <- ai.StreamChunk{Usage: &ai.TokenUsage{
					PromptTokens:     ev.Usage.PromptTokens,
					CompletionTokens: ev.Usage.CompletionTokens,
					TotalTokens:      ev.Usage.TotalTokens,
				}}
			}
		}
		if err := scanner.Err(); err != nil {
			out <- ai.StreamChunk{Err: err}
		}
	}()
	return out, nil
}

func (p *OpenAICompatible) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/models", nil)
	if err != nil {
		return err
	}
	if p.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return providerHTTPError(p.kind, resp)
	}
	return nil
}

func providerHTTPError(kind domain.ProviderKind, resp *http.Response) error {
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	return fmt.Errorf("%s provider error: status %d: %s", kind, resp.StatusCode, strings.TrimSpace(buf.String()))
}
