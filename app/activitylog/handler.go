package activitylog

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service IService
}

func NewHandler(service IService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ListLogs(c fiber.Ctx) error {
	logs, err := h.service.ListLogs(c.Context())
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(logs)
}
