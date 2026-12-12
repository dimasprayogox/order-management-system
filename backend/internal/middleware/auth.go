package middleware

import (
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/model"
	"order-management/internal/service"
	"order-management/pkg/response"
)

const (
	// UserIDHeader simulates active user identity in development; replace with real authentication for production.
	UserIDHeader   = "X-User-ID"
	currentUserKey = "currentUser"
)

// CurrentUser extracts the authenticated user attached by RequireAuth from the Fiber context.
func CurrentUser(c fiber.Ctx) (model.User, bool) {
	user, ok := c.Locals(currentUserKey).(model.User)
	return user, ok
}

// RequireAuth validates the X-User-ID header against the database and attaches the user to the context.
func RequireAuth(userRepo service.UserRepository) fiber.Handler {
	return func(c fiber.Ctx) error {
		if userRepo == nil {
			log.Println("[ERROR] RequireAuth configured with nil userRepo")
			return response.InternalError(c, "Authentication service unavailable")
		}

		rawID := strings.TrimSpace(c.Get(UserIDHeader))
		if rawID == "" {
			return response.Unauthorized(c, "UNAUTHORIZED", "Missing X-User-ID header")
		}

		userID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || userID <= 0 {
			return response.Unauthorized(c, "UNAUTHORIZED", "Invalid X-User-ID header")
		}

		user, err := userRepo.GetByID(c.Context(), userID)
		if err != nil {
			if errors.Is(err, service.ErrUserNotFound) {
				return response.Unauthorized(c, "UNAUTHORIZED", "User not found")
			}
			log.Printf("[ERROR] lookup auth user %d: %v", userID, err)
			return response.InternalError(c, "Failed to verify user identity")
		}

		c.Locals(currentUserKey, user)
		return c.Next()
	}
}

// RequireRole ensures the authenticated user has one of the permitted roles.
func RequireRole(roles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[strings.ToUpper(strings.TrimSpace(r))] = struct{}{}
	}

	return func(c fiber.Ctx) error {
		user, ok := CurrentUser(c)
		if !ok {
			return response.Unauthorized(c, "UNAUTHORIZED", "Authentication required")
		}

		if _, permitted := allowed[strings.ToUpper(strings.TrimSpace(user.Role))]; !permitted {
			return response.Forbidden(c, "FORBIDDEN", "You do not have permission to perform this action")
		}

		return c.Next()
	}
}

// RequireOrderOwnership allows admins or the customer who owns the requested order.
func RequireOrderOwnership(orderRepo service.OrderRepository) fiber.Handler {
	return func(c fiber.Ctx) error {
		user, ok := CurrentUser(c)
		if !ok {
			return response.Unauthorized(c, "UNAUTHORIZED", "Authentication required")
		}

		if strings.EqualFold(user.Role, model.UserRoleAdmin) {
			return c.Next()
		}

		if orderRepo == nil {
			log.Println("[ERROR] RequireOrderOwnership configured with nil orderRepo")
			return response.InternalError(c, "Order service unavailable")
		}

		orderID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || orderID <= 0 {
			return response.BadRequest(c, "INVALID_ORDER_ID", "order id must be a positive integer", nil)
		}

		order, err := orderRepo.GetByID(c.Context(), orderID)
		if err != nil {
			if errors.Is(err, service.ErrOrderNotFound) {
				return response.NotFound(c, "ORDER_NOT_FOUND", "Order not found")
			}
			log.Printf("[ERROR] check order ownership %d: %v", orderID, err)
			return response.InternalError(c, "Failed to verify order access")
		}

		if order.UserID != user.ID {
			return response.Forbidden(c, "FORBIDDEN", "You do not have permission to access this order")
		}

		return c.Next()
	}
}
