package handler

import (
	"github.com/cosmic/backend/internal/domain"
	"github.com/cosmic/backend/internal/transport/http/middleware"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	users domain.UserRepository
}

func NewAuthHandler(users domain.UserRepository) *AuthHandler {
	return &AuthHandler{users: users}
}

// Me returns the current user profile + workspace memberships.
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	user, err := h.users.GetByID(c.UserContext(), uid)
	if err != nil {
		return err
	}
	memberships, err := h.users.Memberships(c.UserContext(), uid)
	if err != nil {
		return err
	}
	return ok(c, fiber.Map{"user": user, "memberships": memberships})
}
