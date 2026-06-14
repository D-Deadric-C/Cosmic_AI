// Package router implements Cosmic's intelligent + manual AI model selection.
package router

import (
	"errors"
	"sort"
	"strings"

	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/domain"
)

// TaskClass categorizes a request for routing.
type TaskClass string

const (
	TaskCoding      TaskClass = "coding"
	TaskResearch    TaskClass = "research"
	TaskLongContext TaskClass = "long_context"
	TaskFastCheap   TaskClass = "fast_cheap"
	TaskVision      TaskClass = "vision"
	TaskOffline     TaskClass = "offline"
	TaskGeneral     TaskClass = "general"
)

// Mode is auto vs manual selection.
type Mode string

const (
	ModeAuto   Mode = "auto"
	ModeManual Mode = "manual"
)

// Request carries the inputs the router needs to decide.
type Request struct {
	Mode Mode
	// Manual selection (when Mode == ModeManual).
	Provider domain.ProviderKind
	Model    string
	// Signals for auto routing.
	Prompt          string
	EstimatedTokens int
	HasImages       bool
	PreferOffline   bool
}

// Candidate is one available model the workspace can use right now.
type Candidate struct {
	Provider domain.ProviderKind
	Model    ai.ModelInfo
}

// Decision is the router's output.
type Decision struct {
	Provider domain.ProviderKind
	Model    string
	Reason   string
	// Fallbacks are tried in order on transient provider failure.
	Fallbacks []Candidate
}

var ErrNoCandidate = errors.New("no enabled provider/model satisfies the request")

// Router selects models using a configurable scoring policy.
type Router struct {
	weights Weights
}

type Weights struct {
	Quality float64
	Cost    float64
	Speed   float64
}

func New() *Router {
	return &Router{weights: Weights{Quality: 1.0, Cost: 0.6, Speed: 0.4}}
}

// Route picks a primary model + fallback chain from the candidate set.
func (r *Router) Route(req Request, candidates []Candidate) (*Decision, error) {
	if len(candidates) == 0 {
		return nil, ErrNoCandidate
	}

	// Manual mode: honor the explicit choice if available.
	if req.Mode == ModeManual && req.Model != "" {
		for _, c := range candidates {
			if c.Provider == req.Provider && c.Model.ID == req.Model {
				return &Decision{Provider: c.Provider, Model: c.Model.ID, Reason: "manual selection"}, nil
			}
		}
		return nil, ErrNoCandidate
	}

	class := Classify(req)

	// Filter by hard capability requirements.
	filtered := make([]Candidate, 0, len(candidates))
	for _, c := range candidates {
		if req.HasImages && !c.Model.SupportsVision {
			continue
		}
		if req.EstimatedTokens > 0 && c.Model.ContextWindow < req.EstimatedTokens {
			continue
		}
		if class == TaskOffline && c.Provider != domain.ProviderOllama {
			continue
		}
		filtered = append(filtered, c)
	}
	if len(filtered) == 0 {
		filtered = candidates // relax rather than fail outright
	}

	// Score and sort descending.
	type scored struct {
		c     Candidate
		score float64
	}
	ranked := make([]scored, 0, len(filtered))
	for _, c := range filtered {
		ranked = append(ranked, scored{c: c, score: r.score(class, c.Model)})
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })

	best := ranked[0].c
	fallbacks := make([]Candidate, 0, len(ranked)-1)
	for _, s := range ranked[1:] {
		fallbacks = append(fallbacks, s.c)
	}
	return &Decision{
		Provider:  best.Provider,
		Model:     best.Model.ID,
		Reason:    string(class),
		Fallbacks: fallbacks,
	}, nil
}

// score combines strength match, cost efficiency and speed.
func (r *Router) score(class TaskClass, m ai.ModelInfo) float64 {
	var quality float64
	for _, s := range m.Strengths {
		if s == string(class) {
			quality = 1.0
			break
		}
	}
	// Cheaper output cost → higher score (avoid div-by-zero).
	costScore := 1.0 / (m.CostOutPer1K + 0.001)
	if costScore > 1.0 {
		costScore = 1.0
	}
	speedScore := float64(m.Speed) / float64(ai.SpeedFastest)

	return r.weights.Quality*quality +
		r.weights.Cost*costScore +
		r.weights.Speed*speedScore
}

// Classify infers the task class from request signals + lightweight heuristics.
func Classify(req Request) TaskClass {
	if req.PreferOffline {
		return TaskOffline
	}
	if req.HasImages {
		return TaskVision
	}
	if req.EstimatedTokens > 100_000 {
		return TaskLongContext
	}

	p := strings.ToLower(req.Prompt)
	switch {
	case containsAny(p, "```", "func ", "def ", "class ", "refactor", "debug", "stack trace", "compile", "bug", "implement"):
		return TaskCoding
	case containsAny(p, "research", "compare", "sources", "cite", "summarize the literature", "latest", "find out"):
		return TaskResearch
	case containsAny(p, "quick", "tl;dr", "simple", "one line"):
		return TaskFastCheap
	default:
		return TaskGeneral
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
