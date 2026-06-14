package middleware

import (
	"context"
	"strings"

	"github.com/cosmic/backend/internal/domain"
	"github.com/cosmic/backend/internal/security"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Auth verifies the Supabase JWT, syncs the local user, and stores identity in
// context. Rejects requests without a valid bearer token.
func Auth(verifier *security.JWTVerifier, users domain.UserRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authz := c.Get("Authorization")
		if !strings.HasPrefix(authz, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "missing bearer token")
		}
		token := strings.TrimPrefix(authz, "Bearer ")

		claims, err := verifier.Verify(token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
		}
		uid, err := uuid.Parse(claims.UserID)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid subject")
		}

		// Keep the local user mirror fresh (best-effort).
		ctx, cancel := context.WithTimeout(c.UserContext(), 3_000_000_000)
		defer cancel()
		_ = users.Upsert(ctx, &domain.User{ID: uid, Email: claims.Email})

		c.Locals(keyUserID, uid)
		c.Locals(keyEmail, claims.Email)
		return c.Next()
	}
}

// Workspace resolves the active workspace from X-Workspace-Id and the caller's
// role within it. Must run after Auth.
func Workspace(users domain.UserRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := c.Get("X-Workspace-Id")
		if raw == "" {
			return fiber.NewError(fiber.StatusBadRequest, "X-Workspace-Id header required")
		}
		wsID, err := uuid.Parse(raw)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid workspace id")
		}
		role, err := users.RoleInWorkspace(c.UserContext(), UserID(c), wsID)
		if err != nil {
			return fiber.NewError(fiber.StatusForbidden, "not a member of this workspace")
		}
		c.Locals(keyWorkspaceID, wsID)
		c.Locals(keyRole, role)
		return c.Next()
	}
}

// Require enforces an RBAC permission for the resolved workspace role.
func Require(permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !security.Can(security.Role(Role(c)), permission) {
			return fiber.NewError(fiber.StatusForbidden, "insufficient permissions")
		}
		return c.Next()
	}
}
