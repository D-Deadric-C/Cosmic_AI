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

// Anthropic implements ai.Provider against the Claude Messages API.
type Anthropic struct {
	apiKey  string
	baseURL string
	models  []ai.ModelInfo
	http    *http.Client
}

func NewAnthropic(apiKey, baseURL string, models []ai.ModelInfo) *Anthropic {
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}
	return &Anthropic{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		models:  models,
		http:    &http.Client{Timeout: 5 * time.Minute},
	}
}

func (p *Anthropic) Kind() domain.ProviderKind             { return domain.ProviderAnthropic }
func (p *Anthropic) Models(context.Context) ([]ai.ModelInfo, error) { return p.models, nil }

// anthropic separates the system prompt from the message list.
func (p *Anthropic) split(req ai.ChatRequest) (system string, msgs []ai.Message) {
	for _, m := range req.Messages {
		if m.Role == "system" {
			if system != "" {
				system += "\n\n"
			}
			system += m.Content
			continue
		}
		msgs = append(msgs, m)
	}
	return system, msgs
}

func (p *Anthropic) headers(r *http.Request) {
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("x-api-key", p.apiKey)
	r.Header.Set("anthropic-version", "2023-06-01")
}

func (p *Anthropic) body(req ai.ChatRequest, stream bool) ([]byte, error) {
	system, msgs := p.split(req)
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096
	}
	return json.Marshal(map[string]any{
		"model":       req.Model,
		"system":      system,
		"messages":    msgs,
		"max_tokens":  maxTokens,
		"temperature": req.Temperature,
		"stream":      stream,
	})
}

func (p *Anthropic) Chat(ctx context.Context, req ai.ChatRequest) (*ai.ChatResponse, error) {
	raw, err := p.body(req, false)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/messages", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	p.headers(httpReq)
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, providerHTTPError(domain.ProviderAnthropic, resp)
	}
	var parsed struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	out := &ai.ChatResponse{Usage: ai.TokenUsage{
		PromptTokens:     parsed.Usage.InputTokens,
		CompletionTokens: parsed.Usage.OutputTokens,
		TotalTokens:      parsed.Usage.InputTokens + parsed.Usage.OutputTokens,
	}}
	for _, c := range parsed.Content {
		out.Content += c.Text
	}
	return out, nil
}

func (p *Anthropic) StreamChat(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	raw, err := p.body(req, true)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/messages", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	p.headers(httpReq)
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, providerHTTPError(domain.ProviderAnthropic, resp)
	}

	out := make(chan ai.StreamChunk)
	go func() {
		defer resp.Body.Close()
		defer close(out)
		var usage ai.TokenUsage
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			var ev struct {
				Type  string `json:"type"`
				Delta struct {
					Text string `json:"text"`
				} `json:"delta"`
				Message struct {
					Usage struct {
						InputTokens int `json:"input_tokens"`
					} `json:"usage"`
				} `json:"message"`
				Usage struct {
					OutputTokens int `json:"output_tokens"`
				} `json:"usage"`
			}
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				continue
			}
			switch ev.Type {
			case "message_start":
				usage.PromptTokens = ev.Message.Usage.InputTokens
			case "content_block_delta":
				if ev.Delta.Text != "" {
					select {
					case out <- ai.StreamChunk{Delta: ev.Delta.Text}:
					case <-ctx.Done():
						return
					}
				}
			case "message_delta":
				usage.CompletionTokens = ev.Usage.OutputTokens
			case "message_stop":
				usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
				out <- ai.StreamChunk{Usage: &usage}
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

func (p *Anthropic) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	// Minimal ping via a 1-token message.
	_, err := p.Chat(ctx, ai.ChatRequest{
		Model:     firstModelID(p.models, "claude-3-5-haiku-latest"),
		Messages:  []ai.Message{{Role: "user", Content: "ping"}},
		MaxTokens: 1,
	})
	return err
}

func firstModelID(models []ai.ModelInfo, fallback string) string {
	if len(models) > 0 {
		return models[0].ID
	}
	return fallback
}
