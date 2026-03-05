package auth

import (
	"errors"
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

func (h *Handler) Login(c fiber.Ctx) error {
	req := new(LoginRequest)
	if err := c.Bind().Body(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	response, err := h.service.Login(c.Context(), req)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) || errors.Is(err, ErrInvalidPassword) {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "email or password is not valid",
			})
		}

		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    response.AccessToken,
		HTTPOnly: true,
	})

	return c.Status(http.StatusOK).JSON(response)
}
