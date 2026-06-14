package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/domain"
)

// Ollama implements ai.Provider for local models (Llama 3, Qwen, Gemma,
// DeepSeek) served by a local Ollama daemon. Supports CUDA via the daemon.
type Ollama struct {
	baseURL string
	http    *http.Client
}

func NewOllama(baseURL string) *Ollama {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	return &Ollama{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Minute},
	}
}

func (p *Ollama) Kind() domain.ProviderKind { return domain.ProviderOllama }

// Models auto-detects locally installed models via /api/tags.
func (p *Ollama) Models(ctx context.Context) ([]ai.ModelInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, providerHTTPError(domain.ProviderOllama, resp)
	}
	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	out := make([]ai.ModelInfo, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		out = append(out, ai.ModelInfo{
			ID:            m.Name,
			Provider:      domain.ProviderOllama,
			Family:        "ollama",
			ContextWindow: 8192,
			Speed:         ai.SpeedFast,
			Strengths:     []string{"offline", "fast_cheap"},
		})
	}
	return out, nil
}

func (p *Ollama) Chat(ctx context.Context, req ai.ChatRequest) (*ai.ChatResponse, error) {
	body, _ := json.Marshal(map[string]any{
		"model":    req.Model,
		"messages": req.Messages,
		"stream":   false,
	})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, providerHTTPError(domain.ProviderOllama, resp)
	}
	var parsed struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		PromptEvalCount int `json:"prompt_eval_count"`
		EvalCount       int `json:"eval_count"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	return &ai.ChatResponse{
		Content: parsed.Message.Content,
		Usage: ai.TokenUsage{
			PromptTokens:     parsed.PromptEvalCount,
			CompletionTokens: parsed.EvalCount,
			TotalTokens:      parsed.PromptEvalCount + parsed.EvalCount,
		},
	}, nil
}

func (p *Ollama) StreamChat(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	body, _ := json.Marshal(map[string]any{
		"model":    req.Model,
		"messages": req.Messages,
		"stream":   true,
	})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, providerHTTPError(domain.ProviderOllama, resp)
	}

	out := make(chan ai.StreamChunk)
	go func() {
		defer resp.Body.Close()
		defer close(out)
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var ev struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
				Done            bool `json:"done"`
				PromptEvalCount int  `json:"prompt_eval_count"`
				EvalCount       int  `json:"eval_count"`
			}
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				continue
			}
			if ev.Message.Content != "" {
				select {
				case out <- ai.StreamChunk{Delta: ev.Message.Content}:
				case <-ctx.Done():
					return
				}
			}
			if ev.Done {
				out <- ai.StreamChunk{Usage: &ai.TokenUsage{
					PromptTokens:     ev.PromptEvalCount,
					CompletionTokens: ev.EvalCount,
					TotalTokens:      ev.PromptEvalCount + ev.EvalCount,
				}}
				out <- ai.StreamChunk{Done: true}
				return
			}
		}
		if err := scanner.Err(); err != nil {
			out <- ai.StreamChunk{Err: err}
		}
	}()
	return out, nil
}

func (p *Ollama) Health(ctx context.Context) error {
	_, err := p.Models(ctx)
	return err
}
