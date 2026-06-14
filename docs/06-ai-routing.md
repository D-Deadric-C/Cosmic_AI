# 06 — AI Routing Design

The routing layer turns "send this message" into "call **this** provider with
**this** model using **this** key", transparently across 7 providers.

## Unified provider interface

Every provider implements one Go interface (see
[`backend/internal/ai/types.go`](../backend/internal/ai/types.go)):

```go
type Provider interface {
    Kind() ProviderKind
    Models(ctx) ([]ModelInfo, error)
    Chat(ctx, ChatRequest) (*ChatResponse, error)         // non-streaming
    StreamChat(ctx, ChatRequest) (<-chan StreamChunk, error)
    Embed(ctx, EmbedRequest) ([][]float32, error)
    Health(ctx) error                                     // for "Test provider"
}
```

`ModelInfo` carries capability tags used by the router:
`{ id, family, context_window, supports_tools, supports_vision, cost_in, cost_out, speed_tier, strengths[] }`.

## Two routing modes

| Mode | Behaviour |
|------|-----------|
| **Manual** | User pins `{provider, model}`. Router validates the key is present + enabled, then dispatches. |
| **Auto** | Router classifies the task and selects the best *enabled* model by a scored policy. |

## Auto-routing pipeline

```
message + context
   │
   ▼
1. CLASSIFY  ──► task class ∈ {coding, research, long_context, fast_cheap,
   │                          vision, offline, general}
   │            signals: prompt heuristics + lightweight classifier + flags
   │                     (attachments? code fences? token estimate? offline?)
   ▼
2. CANDIDATE FILTER  ──► only providers that are enabled, have a valid key,
   │                     and whose models support required capabilities
   │                     (tools/vision/context window ≥ estimated tokens)
   ▼
3. SCORE  ──► score = w_quality·strengthMatch
   │                 + w_cost·(1/cost)
   │                 + w_speed·speedTier
   │                 + w_pref·userPreference
   │                 − penalty(unhealthy, rate-limited)
   ▼
4. SELECT + FALLBACK CHAIN  ──► [primary, secondary, ...] so a 429/5xx
                                transparently retries the next candidate.
```

## Default policy (capability map)

| Task class | Preferred order |
|------------|-----------------|
| **Coding** | Claude (Sonnet/Opus) → GPT (o-series/4.1) → DeepSeek-Coder |
| **Research** | GPT → Gemini (grounded) → Claude |
| **Long context** | Gemini (1M+) → Claude → GPT |
| **Fast / cheap** | DeepSeek → Gemini Flash → GPT-mini |
| **Vision** | GPT-vision → Gemini → Claude |
| **Offline** | Ollama (llama3 / qwen / gemma / deepseek) |
| **General** | user default → cheapest healthy capable model |

Weights and the capability map are **configurable per workspace** (`routing_policy`
JSON), so enterprises can codify their own preferences/cost ceilings.

## Hybrid / local modes

- **Cloud** — only cloud providers considered.
- **Local** — only Ollama; router auto-detects installed models via
  `GET {OLLAMA_HOST}/api/tags` and exposes them as routable.
- **Hybrid** — both; offline/cheap/privacy-tagged tasks prefer Ollama, the rest
  go cloud. If network is unavailable, router fails over to local automatically.

## Resilience

- **Fallback chain** on transient errors (429/5xx/timeout).
- **Circuit breaker** per (provider, model): trip after N consecutive failures,
  half-open probe after cooldown; tripped models are excluded from scoring.
- **Budget guardrails**: per-workspace daily/monthly cost ceilings; router drops
  to cheaper tiers or blocks with a clear error when exceeded.
- **Timeouts + context cancellation** propagate so client disconnects free
  upstream streams immediately.

## Cost & usage accounting

Every call records `prompt/completion tokens × model price` into `message_usage`
and increments Prometheus counters (`cosmic_tokens_total`, `cosmic_cost_usd_total`
labelled by provider/model/workspace). This powers the dashboard and budgets.
