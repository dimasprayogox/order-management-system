package handler

import (
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/middleware"
	"order-management/internal/model"
	"order-management/internal/service"
	"order-management/pkg/response"
)

// OrderHandler handles HTTP endpoints for order creation, lookup, and cancellation.
type OrderHandler struct {
	service *service.OrderService
}

// NewOrderHandler constructs an OrderHandler with the given OrderService.
func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{service: orderService}
}

type createOrderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

type createOrderRequest struct {
	UserID int64                    `json:"user_id"`
	Items  []createOrderItemRequest `json:"items"`
}

// List handles GET /api/v1/orders with optional page, limit, status, and user_id query params.
func (h *OrderHandler) List(c fiber.Ctx) error {
	page, err := parseOptionalPositiveInt(c.Query("page"), "page")
	if err != nil {
		return response.BadRequest(c, "INVALID_QUERY_PARAM", err.Error(), nil)
	}
	limit, err := parseOptionalPositiveInt(c.Query("limit"), "limit")
	if err != nil {
		return response.BadRequest(c, "INVALID_QUERY_PARAM", err.Error(), nil)
	}

	currentUser, ok := middleware.CurrentUser(c)
	if !ok {
		return response.Unauthorized(c, "UNAUTHORIZED", "Authentication required")
	}

	var userID int64
	if strings.EqualFold(currentUser.Role, model.UserRoleCustomer) {
		userID = currentUser.ID
	} else if rawUserID := c.Query("user_id"); rawUserID != "" {
		parsed, err := strconv.ParseInt(rawUserID, 10, 64)
		if err != nil || parsed <= 0 {
			return response.BadRequest(c, "INVALID_QUERY_PARAM", "user_id must be a positive integer", nil)
		}
		userID = parsed
	}

	res, err := h.service.ListOrders(c.Context(), service.OrderListQuery{
		Page:   page,
		Limit:  limit,
		Status: c.Query("status"),
		UserID: userID,
	})
	if err != nil {
		return handleOrderError(c, "list orders", err)
	}

	return response.Paginated(c, res.Items, response.NewMeta(res.Page, res.Limit, res.Total))
}

// GetByID handles GET /api/v1/orders/:id.
func (h *OrderHandler) GetByID(c fiber.Ctx) error {
	id, err := parsePositiveID(c.Params("id"), "order")
	if err != nil {
		return response.BadRequest(c, "INVALID_ORDER_ID", err.Error(), nil)
	}

	order, err := h.service.GetOrder(c.Context(), id)
	if err != nil {
		return handleOrderError(c, "get order", err)
	}

	return response.OK(c, order, "")
}

// Create handles POST /api/v1/orders.
func (h *OrderHandler) Create(c fiber.Ctx) error {
	currentUser, ok := middleware.CurrentUser(c)
	if !ok {
		return response.Unauthorized(c, "UNAUTHORIZED", "Authentication required")
	}

	var req createOrderRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "INVALID_REQUEST_BODY", "Invalid JSON request body", nil)
	}

	items := make([]service.CreateOrderItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, service.CreateOrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	// Always derive the order owner from the authenticated user, never from req.UserID.
	order, err := h.service.CreateOrder(c.Context(), service.CreateOrderInput{
		UserID: currentUser.ID,
		Items:  items,
	})
	if err != nil {
		return handleOrderError(c, "create order", err)
	}

	return response.Created(c, order, "Order created successfully")
}

// Cancel handles POST /api/v1/orders/:id/cancel.
func (h *OrderHandler) Cancel(c fiber.Ctx) error {
	id, err := parsePositiveID(c.Params("id"), "order")
	if err != nil {
		return response.BadRequest(c, "INVALID_ORDER_ID", err.Error(), nil)
	}

	res, err := h.service.CancelOrder(c.Context(), id)
	if err != nil {
		return handleOrderError(c, "cancel order", err)
	}

	msg := "Order cancelled successfully"
	if res.AlreadyCancelled {
		msg = "Order is already cancelled"
	}

	return response.OK(c, res, msg)
}

func handleOrderError(c fiber.Ctx, action string, err error) error {
	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		return response.BadRequest(c, valErr.Code, valErr.Message, valErr.Details)
	}

	var stockErr *service.InsufficientStockError
	if errors.As(err, &stockErr) {
		return response.Conflict(c, "INSUFFICIENT_STOCK", stockErr.Error(), fiber.Map{
			"product_id":         stockErr.ProductID,
			"available_stock":    stockErr.AvailableStock,
			"requested_quantity": stockErr.RequestedQuantity,
		})
	}

	var missingProductErr *service.ProductNotFoundInOrderError
	if errors.As(err, &missingProductErr) {
		return response.Error(c, fiber.StatusNotFound, "PRODUCT_NOT_FOUND", missingProductErr.Error(), fiber.Map{
			"product_id": missingProductErr.ProductID,
		})
	}

	if errors.Is(err, service.ErrUserNotFound) {
		return response.NotFound(c, "USER_NOT_FOUND", "User not found")
	}
	if errors.Is(err, service.ErrOrderNotFound) {
		return response.NotFound(c, "ORDER_NOT_FOUND", "Order not found")
	}

	log.Printf("[ERROR] %s: %v", action, err)
	return response.InternalError(c, "Failed to process order request")
}
