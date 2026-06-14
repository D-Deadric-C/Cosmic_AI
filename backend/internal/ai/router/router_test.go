package router

import (
	"testing"

	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/domain"
)

func candidates() []Candidate {
	var out []Candidate
	for _, k := range []domain.ProviderKind{domain.ProviderOpenAI, domain.ProviderAnthropic, domain.ProviderDeepSeek} {
		for _, m := range ai.Catalog(k) {
			out = append(out, Candidate{Provider: k, Model: m})
		}
	}
	return out
}

func TestClassifyCoding(t *testing.T) {
	got := Classify(Request{Prompt: "please refactor this ```go func main(){}```"})
	if got != TaskCoding {
		t.Fatalf("expected coding, got %s", got)
	}
}

func TestClassifyLongContext(t *testing.T) {
	if got := Classify(Request{EstimatedTokens: 250_000}); got != TaskLongContext {
		t.Fatalf("expected long_context, got %s", got)
	}
}

func TestManualRouteHonored(t *testing.T) {
	r := New()
	d, err := r.Route(Request{
		Mode:     ModeManual,
		Provider: domain.ProviderAnthropic,
		Model:    "claude-3-7-sonnet-latest",
	}, candidates())
	if err != nil {
		t.Fatal(err)
	}
	if d.Provider != domain.ProviderAnthropic || d.Model != "claude-3-7-sonnet-latest" {
		t.Fatalf("manual selection not honored: %+v", d)
	}
}

func TestAutoRouteReturnsCandidate(t *testing.T) {
	r := New()
	d, err := r.Route(Request{Mode: ModeAuto, Prompt: "refactor my function"}, candidates())
	if err != nil {
		t.Fatal(err)
	}
	if d.Model == "" {
		t.Fatal("expected a model to be chosen")
	}
}

func TestNoCandidates(t *testing.T) {
	r := New()
	if _, err := r.Route(Request{Mode: ModeAuto}, nil); err == nil {
		t.Fatal("expected ErrNoCandidate")
	}
}
