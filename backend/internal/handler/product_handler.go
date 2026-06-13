package handler

import (
	"time"

	"wms/internal/dto"
	"wms/internal/repository"
	"wms/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type ProductHandler struct {
	repo     repository.ProductRepository
	validate *validator.Validate
}

func NewProductHandler(repo repository.ProductRepository, validate *validator.Validate) *ProductHandler {
	return &ProductHandler{repo: repo, validate: validate}
}

// ListProducts godoc
// @Summary List products
// @Tags products
// @Accept json
// @Produce json
// @Param page query int false "Page" default(1)
// @Param limit query int false "Limit" default(20)
// @Success 200 {object} response.PaginatedResponse[dto.ProductResponse]
// @Router /products [get]
func (h *ProductHandler) ListProducts(c *fiber.Ctx) error {
	var q dto.PaginationQuery
	if err := c.QueryParser(&q); err != nil {
		return response.BadRequest(c, "invalid query", nil)
	}
	q.SetDefaults()

	items, total, err := h.repo.List(c.Context(), q)
	if err != nil {
		return response.InternalError(c, err)
	}

	result := make([]dto.ProductResponse, 0, len(items))
	for _, item := range items {
		result = append(result, dto.ProductResponse{
			ID:        item.ID,
			Name:      item.Name,
			SKU:       item.SKU,
			CreatedAt: item.CreatedAt.Format(time.RFC3339),
		})
	}

	return response.Paginated(c, result, total, q)
}
