// Package middleware holds Fiber middleware: auth, rbac, rate limiting, etc.
package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Fiber Locals keys.
const (
	keyUserID      = "user_id"
	keyEmail       = "email"
	keyWorkspaceID = "workspace_id"
	keyRole        = "role"
)

// UserID returns the authenticated user id from context.
func UserID(c *fiber.Ctx) uuid.UUID {
	if v, ok := c.Locals(keyUserID).(uuid.UUID); ok {
		return v
	}
	return uuid.Nil
}

func Email(c *fiber.Ctx) string {
	s, _ := c.Locals(keyEmail).(string)
	return s
}

// WorkspaceID returns the active workspace id from the X-Workspace-Id header.
func WorkspaceID(c *fiber.Ctx) uuid.UUID {
	if v, ok := c.Locals(keyWorkspaceID).(uuid.UUID); ok {
		return v
	}
	return uuid.Nil
}

func Role(c *fiber.Ctx) string {
	s, _ := c.Locals(keyRole).(string)
	return s
}
