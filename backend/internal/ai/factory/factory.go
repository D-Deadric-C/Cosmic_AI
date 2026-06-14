// Package factory builds live ai.Provider instances from configuration.
// It lives in its own package to avoid an import cycle between the `ai` type
// package and the `ai/provider` implementations (both depend on `ai`).
package factory

import (
	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/ai/provider"
	"github.com/cosmic/backend/internal/domain"
)

// Build constructs a live Provider from a kind + decrypted API key. baseURL
// overrides the provider default when set (self-hosted Ollama, proxies, etc.).
func Build(kind domain.ProviderKind, apiKey, baseURL string) ai.Provider {
	models := ai.Catalog(kind)
	switch kind {
	case domain.ProviderAnthropic:
		return provider.NewAnthropic(apiKey, baseURL, models)
	case domain.ProviderOllama:
		return provider.NewOllama(baseURL)
	case domain.ProviderOpenAI, domain.ProviderDeepSeek, domain.ProviderGrok,
		domain.ProviderOpenRouter, domain.ProviderGemini:
		url := baseURL
		if url == "" {
			url = ai.BaseURL(kind)
		}
		return provider.NewOpenAICompatible(kind, apiKey, url, models)
	default:
		return nil
	}
}
