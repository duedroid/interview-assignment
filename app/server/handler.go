package server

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

func (h *Handler) ListServers(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	if userID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	resp, err := h.service.ListServers(c.Context(), userID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(resp)
}

func (h *Handler) CreateServer(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	if userID == "" {
		return c.Status(http.StatusUnauthorized).JSON(CreateServerResponse{
			Success: false,
			Error:   "Unauthorized",
		})
	}

	req := new(CreateServerRequest)
	if err := c.Bind().Body(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(CreateServerResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	resp, err := h.service.CreateServer(c.Context(), userID, req)
	if err != nil {
		if errors.Is(err, ErrSKUNotFound) {
			return c.Status(http.StatusBadRequest).JSON(CreateServerResponse{
				Success: false,
				Error:   "Invalid SKU",
			})
		}
		if errors.Is(err, ErrInfraClientError) {
			return c.Status(http.StatusBadRequest).JSON(CreateServerResponse{
				Success: false,
				Error:   "Infrastructure client error",
			})
		}
		if errors.Is(err, ErrInfraTimeout) {
			return c.Status(http.StatusGatewayTimeout).JSON(CreateServerResponse{
				Success: false,
				Error:   "Infrastructure service timed out, please try again later",
			})
		}
		if errors.Is(err, ErrInfraUnavailable) {
			return c.Status(http.StatusServiceUnavailable).JSON(CreateServerResponse{
				Success: false,
				Error:   "Infrastructure service is currently unavailable, please try again later",
			})
		}
		return c.Status(http.StatusInternalServerError).JSON(CreateServerResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(resp)
}

func (h *Handler) ChangePowerStatus(c fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	if userID == "" {
		return c.Status(http.StatusUnauthorized).JSON(ChangePowerStatusResponse{
			Success: false,
			Error:   "Unauthorized",
		})
	}

	serverID := c.Params("server_id")
	if serverID == "" {
		return c.Status(http.StatusBadRequest).JSON(ChangePowerStatusResponse{
			Success: false,
			Error:   "Server id is required",
		})
	}

	req := new(ChangePowerStatusRequest)
	if err := c.Bind().Body(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(ChangePowerStatusResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	if req.Action != string(PowerStatusOn) && req.Action != string(PowerStatusOff) {
		return c.Status(http.StatusBadRequest).JSON(ChangePowerStatusResponse{
			Success: false,
			Error:   "Invalid action",
		})
	}

	req.ServerID = serverID

	resp, err := h.service.ChangePowerStatus(c.Context(), userID, req)
	if err != nil {
		if errors.Is(err, ErrUserNotOwnedServer) {
			return c.Status(http.StatusUnauthorized).JSON(ChangePowerStatusResponse{
				Success: false,
				Error:   "Unauthorized",
			})
		}

		if errors.Is(err, ErrServerNotFound) {
			return c.Status(http.StatusNotFound).JSON(ChangePowerStatusResponse{
				Success: false,
				Error:   "Server not found",
			})
		}

		if errors.Is(err, ErrInfraClientError) {
			return c.Status(http.StatusBadRequest).JSON(ChangePowerStatusResponse{
				Success: false,
				Error:   "Infrastructure client error",
			})
		}

		if errors.Is(err, ErrInfraTimeout) {
			return c.Status(http.StatusGatewayTimeout).JSON(ChangePowerStatusResponse{
				Success: false,
				Error:   "Infrastructure service timed out, please try again later",
			})
		}

		if errors.Is(err, ErrInfraUnavailable) {
			return c.Status(http.StatusServiceUnavailable).JSON(ChangePowerStatusResponse{
				Success: false,
				Error:   "Infrastructure service is currently unavailable, please try again later",
			})
		}

		return c.Status(http.StatusInternalServerError).JSON(ChangePowerStatusResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(resp)
}
