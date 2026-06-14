package handler

import (
	"github.com/cosmic/backend/internal/ai"
	"github.com/cosmic/backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type ModelsHandler struct{}

func NewModelsHandler() *ModelsHandler { return &ModelsHandler{} }

// List returns the full routable model catalogue with capabilities.
func (h *ModelsHandler) List(c *fiber.Ctx) error {
	kinds := []domain.ProviderKind{
		domain.ProviderOpenAI, domain.ProviderAnthropic, domain.ProviderGemini,
		domain.ProviderGrok, domain.ProviderDeepSeek, domain.ProviderOpenRouter,
	}
	var all []ai.ModelInfo
	for _, k := range kinds {
		all = append(all, ai.Catalog(k)...)
	}
	return ok(c, all)
}
