package response

import (
	"net/http"

	"wms/internal/dto"

	"github.com/gofiber/fiber/v2"
)

func Success(c *fiber.Ctx, data any) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "OK",
		"data":    data,
	})
}

func Created(c *fiber.Ctx, data any) error {
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Created",
		"data":    data,
	})
}

func Paginated[T any](c *fiber.Ctx, items []T, total int64, q dto.PaginationQuery) error {
	pages := total / int64(q.Limit)
	if total%int64(q.Limit) != 0 {
		pages++
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "OK",
		"data":    items,
		"pagination": fiber.Map{
			"page":        q.Page,
			"limit":       q.Limit,
			"total":       total,
			"total_pages": pages,
		},
	})
}

func BadRequest(c *fiber.Ctx, message string, errors any) error {
	return c.Status(http.StatusBadRequest).JSON(fiber.Map{
		"success": false,
		"message": message,
		"errors":  errors,
	})
}

func Unauthorized(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
		"success": false,
		"message": message,
	})
}

func Forbidden(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"message": message,
	})
}

func InternalError(c *fiber.Ctx, err error) error {
	_ = err
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
		"success": false,
		"message": "internal server error",
	})
}
