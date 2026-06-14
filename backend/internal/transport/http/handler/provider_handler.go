package handler

import (
	"github.com/cosmic/backend/internal/domain"
	"github.com/cosmic/backend/internal/transport/http/middleware"
	"github.com/cosmic/backend/internal/usecase"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ProviderHandler struct {
	uc *usecase.ProviderUsecase
}

func NewProviderHandler(uc *usecase.ProviderUsecase) *ProviderHandler {
	return &ProviderHandler{uc: uc}
}

func (h *ProviderHandler) List(c *fiber.Ctx) error {
	list, err := h.uc.List(c.UserContext(), middleware.WorkspaceID(c))
	if err != nil {
		return err
	}
	return ok(c, list)
}

type addProviderReq struct {
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	APIKey  string `json:"api_key"`
	BaseURL string `json:"base_url"`
}

func (h *ProviderHandler) Add(c *fiber.Ctx) error {
	var req addProviderReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Kind == "" {
		return fiber.NewError(fiber.StatusBadRequest, "kind required")
	}
	p, err := h.uc.Add(c.UserContext(), usecase.AddProviderInput{
		WorkspaceID: middleware.WorkspaceID(c),
		Kind:        domain.ProviderKind(req.Kind),
		Label:       req.Label,
		APIKey:      req.APIKey,
		BaseURL:     req.BaseURL,
	})
	if err != nil {
		return err
	}
	return created(c, p)
}

type patchProviderReq struct {
	Enabled *bool `json:"enabled"`
}

func (h *ProviderHandler) Patch(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	var req patchProviderReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Enabled == nil {
		return fiber.NewError(fiber.StatusBadRequest, "nothing to update")
	}
	p, err := h.uc.SetEnabled(c.UserContext(), middleware.WorkspaceID(c), id, *req.Enabled)
	if err != nil {
		return err
	}
	return ok(c, p)
}

func (h *ProviderHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	if err := h.uc.Delete(c.UserContext(), middleware.WorkspaceID(c), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *ProviderHandler) Test(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	status, err := h.uc.Test(c.UserContext(), middleware.WorkspaceID(c), id)
	if err != nil {
		return err
	}
	return ok(c, fiber.Map{"status": status})
}
