package ai

import "github.com/cosmic/backend/internal/domain"

// Catalog returns the default routable model catalogue per provider, with
// capability/cost metadata used by the router's scoring. Prices are indicative
// USD per 1K tokens and should be kept current (or fetched dynamically).
func Catalog(kind domain.ProviderKind) []ModelInfo {
	switch kind {
	case domain.ProviderOpenAI:
		return []ModelInfo{
			{ID: "gpt-4.1", Provider: kind, Family: "gpt", ContextWindow: 1_000_000, SupportsTools: true, SupportsVision: true, CostInPer1K: 0.002, CostOutPer1K: 0.008, Speed: SpeedStandard, Strengths: []string{"research", "general", "coding", "vision"}},
			{ID: "gpt-4.1-mini", Provider: kind, Family: "gpt", ContextWindow: 1_000_000, SupportsTools: true, SupportsVision: true, CostInPer1K: 0.0004, CostOutPer1K: 0.0016, Speed: SpeedFast, Strengths: []string{"fast_cheap", "general"}},
			{ID: "o4-mini", Provider: kind, Family: "o", ContextWindow: 200_000, SupportsTools: true, CostInPer1K: 0.0011, CostOutPer1K: 0.0044, Speed: SpeedStandard, Strengths: []string{"coding", "research"}},
		}
	case domain.ProviderAnthropic:
		return []ModelInfo{
			{ID: "claude-3-7-sonnet-latest", Provider: kind, Family: "claude", ContextWindow: 200_000, SupportsTools: true, SupportsVision: true, CostInPer1K: 0.003, CostOutPer1K: 0.015, Speed: SpeedStandard, Strengths: []string{"coding", "research", "general"}},
			{ID: "claude-3-5-haiku-latest", Provider: kind, Family: "claude", ContextWindow: 200_000, SupportsTools: true, CostInPer1K: 0.0008, CostOutPer1K: 0.004, Speed: SpeedFast, Strengths: []string{"fast_cheap", "coding"}},
		}
	case domain.ProviderGemini:
		return []ModelInfo{
			{ID: "gemini-2.5-pro", Provider: kind, Family: "gemini", ContextWindow: 2_000_000, SupportsTools: true, SupportsVision: true, CostInPer1K: 0.00125, CostOutPer1K: 0.01, Speed: SpeedStandard, Strengths: []string{"long_context", "research", "vision"}},
			{ID: "gemini-2.5-flash", Provider: kind, Family: "gemini", ContextWindow: 1_000_000, SupportsTools: true, SupportsVision: true, CostInPer1K: 0.0003, CostOutPer1K: 0.0025, Speed: SpeedFastest, Strengths: []string{"fast_cheap", "long_context"}},
		}
	case domain.ProviderGrok:
		return []ModelInfo{
			{ID: "grok-4", Provider: kind, Family: "grok", ContextWindow: 256_000, SupportsTools: true, CostInPer1K: 0.003, CostOutPer1K: 0.015, Speed: SpeedStandard, Strengths: []string{"research", "general", "coding"}},
		}
	case domain.ProviderDeepSeek:
		return []ModelInfo{
			{ID: "deepseek-chat", Provider: kind, Family: "deepseek", ContextWindow: 128_000, SupportsTools: true, CostInPer1K: 0.00027, CostOutPer1K: 0.0011, Speed: SpeedFast, Strengths: []string{"fast_cheap", "general"}},
			{ID: "deepseek-reasoner", Provider: kind, Family: "deepseek", ContextWindow: 128_000, SupportsTools: true, CostInPer1K: 0.00055, CostOutPer1K: 0.0022, Speed: SpeedStandard, Strengths: []string{"coding", "fast_cheap"}},
		}
	case domain.ProviderOpenRouter:
		return []ModelInfo{
			{ID: "openrouter/auto", Provider: kind, Family: "openrouter", ContextWindow: 200_000, SupportsTools: true, CostInPer1K: 0.002, CostOutPer1K: 0.008, Speed: SpeedStandard, Strengths: []string{"general"}},
		}
	default:
		return nil
	}
}

// BaseURL returns the default OpenAI-compatible base URL for a provider.
func BaseURL(kind domain.ProviderKind) string {
	switch kind {
	case domain.ProviderOpenAI:
		return "https://api.openai.com/v1"
	case domain.ProviderDeepSeek:
		return "https://api.deepseek.com/v1"
	case domain.ProviderGrok:
		return "https://api.x.ai/v1"
	case domain.ProviderOpenRouter:
		return "https://openrouter.ai/api/v1"
	case domain.ProviderGemini:
		return "https://generativelanguage.googleapis.com/v1beta/openai"
	default:
		return ""
	}
}
