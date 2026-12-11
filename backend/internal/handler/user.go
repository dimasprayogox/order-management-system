package handler

import (
	"log"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/service"
	"order-management/pkg/response"
)

// UserHandler handles HTTP endpoints for user resources.
type UserHandler struct {
	service *service.UserService
}

// NewUserHandler constructs a UserHandler with the given UserService.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{service: userService}
}

// List handles GET /api/v1/users and returns all users for customer selection.
func (h *UserHandler) List(c fiber.Ctx) error {
	users, err := h.service.ListUsers(c.Context())
	if err != nil {
		log.Printf("[ERROR] list users: %v", err)
		return response.InternalError(c, "Failed to retrieve users")
	}

	return response.OK(c, users, "")
}
