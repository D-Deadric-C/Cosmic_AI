// Package handler contains thin HTTP handlers that delegate to usecases.
package handler

import (
	"errors"

	"github.com/cosmic/backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func ok(c *fiber.Ctx, data any) error {
	return c.JSON(fiber.Map{
		"data": data,
		"meta": fiber.Map{"request_id": c.Locals("requestid")},
	})
}

func created(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": data,
		"meta": fiber.Map{"request_id": c.Locals("requestid")},
	})
}

// ErrorHandler maps domain + Fiber errors to a consistent JSON envelope.
func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := "internal error"
	slug := "internal_error"

	var fe *fiber.Error
	switch {
	case errors.As(err, &fe):
		code = fe.Code
		msg = fe.Message
		slug = httpSlug(code)
	case errors.Is(err, domain.ErrNotFound):
		code, slug, msg = fiber.StatusNotFound, "not_found", err.Error()
	case errors.Is(err, domain.ErrForbidden):
		code, slug, msg = fiber.StatusForbidden, "forbidden", err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		code, slug, msg = fiber.StatusUnauthorized, "unauthorized", err.Error()
	case errors.Is(err, domain.ErrConflict):
		code, slug, msg = fiber.StatusConflict, "conflict", err.Error()
	case errors.Is(err, domain.ErrValidation):
		code, slug, msg = fiber.StatusBadRequest, "validation_failed", err.Error()
	case errors.Is(err, domain.ErrUnavailable):
		code, slug, msg = fiber.StatusServiceUnavailable, "unavailable", err.Error()
	}

	return c.Status(code).JSON(fiber.Map{
		"error": fiber.Map{"code": slug, "message": msg},
		"meta":  fiber.Map{"request_id": c.Locals("requestid")},
	})
}

func httpSlug(code int) string {
	switch code {
	case fiber.StatusBadRequest:
		return "bad_request"
	case fiber.StatusUnauthorized:
		return "unauthorized"
	case fiber.StatusForbidden:
		return "forbidden"
	case fiber.StatusNotFound:
		return "not_found"
	case fiber.StatusTooManyRequests:
		return "rate_limited"
	default:
		return "error"
	}
}
