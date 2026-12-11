package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"order-management/internal/model"
)

const (
	defaultOrderPage  = 1
	defaultOrderLimit = 10
	maxOrderLimit     = 100
)

var (
	// ErrUserNotFound indicates the requested user does not exist.
	ErrUserNotFound = errors.New("user not found")
	// ErrOrderNotFound indicates the requested order does not exist.
	ErrOrderNotFound = errors.New("order not found")
	// ErrInsufficientStock indicates a product does not have enough stock to fulfill an order.
	ErrInsufficientStock = errors.New("insufficient stock")

	tempOrderSeq atomic.Uint64
)

// InsufficientStockError provides structured stock conflict details.
type InsufficientStockError struct {
	ProductID         int64
	ProductName       string
	AvailableStock    int
	RequestedQuantity int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("Insufficient stock for product: %s", e.ProductName)
}

func (e *InsufficientStockError) Unwrap() error {
	return ErrInsufficientStock
}

// ProductNotFoundInOrderError identifies a missing product referenced in an order request.
type ProductNotFoundInOrderError struct {
	ProductID int64
}

func (e *ProductNotFoundInOrderError) Error() string {
	return fmt.Sprintf("Product %d not found", e.ProductID)
}

func (e *ProductNotFoundInOrderError) Unwrap() error {
	return ErrProductNotFound
}

// CreateOrderItemInput represents a single requested product and quantity.
type CreateOrderItemInput struct {
	ProductID int64
	Quantity  int
}

// CreateOrderInput holds the payload for creating an order.
type CreateOrderInput struct {
	UserID int64
	Items  []CreateOrderItemInput
}

// OrderListQuery defines pagination and filter options for listing orders.
type OrderListQuery struct {
	Page   int
	Limit  int
	Status string
	UserID int64
}

// OrderUserSummary represents minimal customer info on order list items.
type OrderUserSummary struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// OrderListItem represents a single order row in GET /orders.
type OrderListItem struct {
	ID          int64            `json:"id"`
	OrderNumber string           `json:"order_number"`
	User        OrderUserSummary `json:"user"`
	TotalItems  int              `json:"total_items"`
	TotalAmount int64            `json:"total_amount"`
	Status      string           `json:"status"`
	CreatedAt   time.Time        `json:"created_at"`
}

// OrderListResult holds paginated orders and total count.
type OrderListResult struct {
	Items []OrderListItem
	Page  int
	Limit int
	Total int64
}

// OrderItemDetail represents a line item snapshot in order creation/detail responses.
type OrderItemDetail struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	UnitPrice   int64  `json:"unit_price"`
	Quantity    int    `json:"quantity"`
	Subtotal    int64  `json:"subtotal"`
}

// OrderDetail represents a complete order with items and customer metadata.
type OrderDetail struct {
	ID          int64             `json:"id"`
	OrderNumber string            `json:"order_number"`
	UserID      int64             `json:"user_id"`
	User        *OrderUserSummary `json:"user,omitempty"`
	Items       []OrderItemDetail `json:"items"`
	TotalItems  int               `json:"total_items"`
	TotalAmount int64             `json:"total_amount"`
	Status      string            `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	CancelledAt *time.Time        `json:"cancelled_at,omitempty"`
}

// CancelOrderResult represents the outcome of cancelling an order.
type CancelOrderResult struct {
	ID               int64      `json:"id"`
	Status           string     `json:"status"`
	CancelledAt      *time.Time `json:"cancelled_at"`
	AlreadyCancelled bool       `json:"-"`
}

// OrderRepository defines persistence and transactional boundaries for orders.
type OrderRepository interface {
	List(ctx context.Context, page, limit int, status string, userID int64) ([]model.Order, int64, error)
	GetByID(ctx context.Context, id int64) (model.Order, error)
	CreateOrderTx(ctx context.Context, userID int64, items []CreateOrderItemInput) (model.Order, error)
	CancelOrderTx(ctx context.Context, orderID int64) (CancelOrderResult, error)
}

// GORMOrderRepository implements OrderRepository using GORM transactions and row-level locking.
type GORMOrderRepository struct {
	db *gorm.DB
}

// NewGORMOrderRepository constructs a GORM-backed OrderRepository.
func NewGORMOrderRepository(db *gorm.DB) *GORMOrderRepository {
	return &GORMOrderRepository{db: db}
}

// List returns paginated orders with preloaded user and items ordered newest first.
func (r *GORMOrderRepository) List(ctx context.Context, page, limit int, status string, userID int64) ([]model.Order, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Order{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var orders []model.Order
	offset := (page - 1) * limit
	if err := query.
		Preload("User").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// GetByID retrieves an order with its customer and line items.
func (r *GORMOrderRepository) GetByID(ctx context.Context, id int64) (model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Items", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		First(&order, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	return order, nil
}

// CreateOrderTx validates user and stock under FOR UPDATE locks, creates the order and items, and deducts stock atomically.
func (r *GORMOrderRepository) CreateOrderTx(ctx context.Context, userID int64, items []CreateOrderItemInput) (model.Order, error) {
	var created model.Order

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Select("id", "name", "email").First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}

		productIDs := make([]int64, 0, len(items))
		qtyByProduct := make(map[int64]int, len(items))
		for _, item := range items {
			productIDs = append(productIDs, item.ProductID)
			qtyByProduct[item.ProductID] = item.Quantity
		}
		sort.Slice(productIDs, func(i, j int) bool { return productIDs[i] < productIDs[j] })

		var lockedProducts []model.Product
		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ?", productIDs).
			Order("id ASC").
			Find(&lockedProducts).Error; err != nil {
			return err
		}

		productsByID := make(map[int64]model.Product, len(lockedProducts))
		for _, p := range lockedProducts {
			productsByID[p.ID] = p
		}

		// Validate all items before performing any stock deduction.
		for _, pid := range productIDs {
			product, ok := productsByID[pid]
			if !ok {
				return &ProductNotFoundInOrderError{ProductID: pid}
			}
			reqQty := qtyByProduct[pid]
			if product.Stock < reqQty {
				return &InsufficientStockError{
					ProductID:         product.ID,
					ProductName:       product.Name,
					AvailableStock:    product.Stock,
					RequestedQuantity: reqQty,
				}
			}
		}

		now := time.Now().UTC()
		var totalAmount int64
		orderItems := make([]model.OrderItem, 0, len(items))
		for _, item := range items {
			product := productsByID[item.ProductID]
			subtotal := product.Price * int64(item.Quantity)
			totalAmount += subtotal
			orderItems = append(orderItems, model.OrderItem{
				ProductID:   product.ID,
				ProductName: product.Name,
				UnitPrice:   product.Price,
				Quantity:    item.Quantity,
				Subtotal:    subtotal,
				CreatedAt:   now,
			})
		}

		tempNumber := fmt.Sprintf("TMP-%d-%d", now.UnixNano(), tempOrderSeq.Add(1))
		order := model.Order{
			OrderNumber: tempNumber,
			UserID:      user.ID,
			Status:      model.OrderStatusCompleted,
			TotalAmount: totalAmount,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		orderNumber := fmt.Sprintf("ORD-%s-%04d", now.Format("20060102"), order.ID)
		if err := tx.Model(&order).Update("order_number", orderNumber).Error; err != nil {
			return err
		}
		order.OrderNumber = orderNumber

		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := tx.Create(&orderItems).Error; err != nil {
			return err
		}

		// Deduct stock in consistent ascending product ID order with an atomic stock >= qty guard.
		for _, pid := range productIDs {
			reqQty := qtyByProduct[pid]
			res := tx.Model(&model.Product{}).
				Where("id = ? AND stock >= ?", pid, reqQty).
				Updates(map[string]any{
					"stock":      gorm.Expr("stock - ?", reqQty),
					"updated_at": now,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				product := productsByID[pid]
				return &InsufficientStockError{
					ProductID:         product.ID,
					ProductName:       product.Name,
					AvailableStock:    product.Stock,
					RequestedQuantity: reqQty,
				}
			}
		}

		order.User = &user
		order.Items = orderItems
		created = order
		return nil
	})
	if err != nil {
		return model.Order{}, err
	}

	return created, nil
}

// CancelOrderTx transitions a COMPLETED order to CANCELLED and restores stock once atomically.
func (r *GORMOrderRepository) CancelOrderTx(ctx context.Context, orderID int64) (CancelOrderResult, error) {
	var result CancelOrderResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}

		if order.Status == model.OrderStatusCancelled {
			result = CancelOrderResult{
				ID:               order.ID,
				Status:           order.Status,
				CancelledAt:      order.CancelledAt,
				AlreadyCancelled: true,
			}
			return nil
		}

		now := time.Now().UTC()
		transition := tx.Model(&model.Order{}).
			Where("id = ? AND status = ?", order.ID, model.OrderStatusCompleted).
			Updates(map[string]any{
				"status":       model.OrderStatusCancelled,
				"cancelled_at": now,
				"updated_at":   now,
			})
		if transition.Error != nil {
			return transition.Error
		}
		if transition.RowsAffected != 1 {
			result = CancelOrderResult{
				ID:               order.ID,
				Status:           model.OrderStatusCancelled,
				CancelledAt:      order.CancelledAt,
				AlreadyCancelled: true,
			}
			return nil
		}

		var items []model.OrderItem
		if err := tx.Where("order_id = ?", order.ID).Order("product_id ASC").Find(&items).Error; err != nil {
			return err
		}

		for _, item := range items {
			res := tx.Model(&model.Product{}).
				Where("id = ?", item.ProductID).
				Updates(map[string]any{
					"stock":      gorm.Expr("stock + ?", item.Quantity),
					"updated_at": now,
				})
			if res.Error != nil {
				return res.Error
			}
		}

		result = CancelOrderResult{
			ID:               order.ID,
			Status:           model.OrderStatusCancelled,
			CancelledAt:      &now,
			AlreadyCancelled: false,
		}
		return nil
	})
	if err != nil {
		return CancelOrderResult{}, err
	}

	return result, nil
}

// OrderService provides order creation, retrieval, and idempotent cancellation use cases.
type OrderService struct {
	repo OrderRepository
}

// NewOrderService constructs an OrderService with the given repository.
func NewOrderService(repo OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// ListOrders returns paginated orders filtered by optional status and user_id.
func (s *OrderService) ListOrders(ctx context.Context, q OrderListQuery) (OrderListResult, error) {
	page := q.Page
	if page <= 0 {
		page = defaultOrderPage
	}

	limit := q.Limit
	if limit <= 0 {
		limit = defaultOrderLimit
	} else if limit > maxOrderLimit {
		limit = maxOrderLimit
	}

	status := strings.ToUpper(strings.TrimSpace(q.Status))
	if status != "" && status != model.OrderStatusCompleted && status != model.OrderStatusCancelled {
		return OrderListResult{}, &ValidationError{
			Code:    "INVALID_QUERY_PARAM",
			Message: "status must be COMPLETED or CANCELLED",
			Details: map[string]any{"field": "status"},
		}
	}

	orders, total, err := s.repo.List(ctx, page, limit, status, q.UserID)
	if err != nil {
		return OrderListResult{}, err
	}

	items := make([]OrderListItem, 0, len(orders))
	for _, o := range orders {
		var userSummary OrderUserSummary
		if o.User != nil {
			userSummary = OrderUserSummary{
				ID:   o.User.ID,
				Name: o.User.Name,
			}
		} else {
			userSummary = OrderUserSummary{ID: o.UserID}
		}

		items = append(items, OrderListItem{
			ID:          o.ID,
			OrderNumber: o.OrderNumber,
			User:        userSummary,
			TotalItems:  sumOrderItemQuantities(o.Items),
			TotalAmount: o.TotalAmount,
			Status:      o.Status,
			CreatedAt:   o.CreatedAt,
		})
	}

	return OrderListResult{
		Items: items,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

// GetOrder retrieves full details for a single order.
func (s *OrderService) GetOrder(ctx context.Context, id int64) (OrderDetail, error) {
	if id <= 0 {
		return OrderDetail{}, &ValidationError{
			Code:    "INVALID_ORDER_ID",
			Message: "Order ID must be a positive integer",
		}
	}

	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return OrderDetail{}, err
	}
	return toOrderDetail(order), nil
}

// CreateOrder validates the request, aggregates duplicate product IDs, and creates the order atomically.
func (s *OrderService) CreateOrder(ctx context.Context, input CreateOrderInput) (OrderDetail, error) {
	if input.UserID <= 0 {
		return OrderDetail{}, &ValidationError{
			Code:    "VALIDATION_ERROR",
			Message: "user_id must be a positive integer",
			Details: map[string]any{"field": "user_id"},
		}
	}
	if len(input.Items) == 0 {
		return OrderDetail{}, &ValidationError{
			Code:    "VALIDATION_ERROR",
			Message: "Order must contain at least one item",
			Details: map[string]any{"field": "items"},
		}
	}

	// Aggregate duplicate product IDs while preserving first-seen order.
	aggregated := make([]CreateOrderItemInput, 0, len(input.Items))
	indexByProduct := make(map[int64]int, len(input.Items))
	for i, item := range input.Items {
		if item.ProductID <= 0 {
			return OrderDetail{}, &ValidationError{
				Code:    "VALIDATION_ERROR",
				Message: "product_id must be a positive integer",
				Details: map[string]any{"field": "items", "index": i},
			}
		}
		if item.Quantity <= 0 {
			return OrderDetail{}, &ValidationError{
				Code:    "VALIDATION_ERROR",
				Message: "quantity must be greater than zero",
				Details: map[string]any{"field": "items", "index": i, "product_id": item.ProductID},
			}
		}

		if idx, exists := indexByProduct[item.ProductID]; exists {
			aggregated[idx].Quantity += item.Quantity
			continue
		}
		indexByProduct[item.ProductID] = len(aggregated)
		aggregated = append(aggregated, CreateOrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	order, err := s.repo.CreateOrderTx(ctx, input.UserID, aggregated)
	if err != nil {
		return OrderDetail{}, err
	}

	return toOrderDetail(order), nil
}

// CancelOrder cancels an active order and restores its stock once.
func (s *OrderService) CancelOrder(ctx context.Context, id int64) (CancelOrderResult, error) {
	if id <= 0 {
		return CancelOrderResult{}, &ValidationError{
			Code:    "INVALID_ORDER_ID",
			Message: "Order ID must be a positive integer",
		}
	}
	return s.repo.CancelOrderTx(ctx, id)
}

func sumOrderItemQuantities(items []model.OrderItem) int {
	total := 0
	for _, item := range items {
		total += item.Quantity
	}
	return total
}

func toOrderDetail(o model.Order) OrderDetail {
	detailItems := make([]OrderItemDetail, 0, len(o.Items))
	for _, item := range o.Items {
		detailItems = append(detailItems, OrderItemDetail{
			ProductID:   item.ProductID,
			ProductName: item.ProductName,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
			Subtotal:    item.Subtotal,
		})
	}

	var user *OrderUserSummary
	if o.User != nil {
		user = &OrderUserSummary{
			ID:   o.User.ID,
			Name: o.User.Name,
		}
	}

	return OrderDetail{
		ID:          o.ID,
		OrderNumber: o.OrderNumber,
		UserID:      o.UserID,
		User:        user,
		Items:       detailItems,
		TotalItems:  sumOrderItemQuantities(o.Items),
		TotalAmount: o.TotalAmount,
		Status:      o.Status,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
		CancelledAt: o.CancelledAt,
	}
}
