package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"order-management/internal/model"
)

type stubOrderRepo struct {
	users    map[int64]model.User
	products map[int64]model.Product
	orders   map[int64]model.Order
	nextID   int64
	err      error
}

func newStubOrderRepo() *stubOrderRepo {
	return &stubOrderRepo{
		users: map[int64]model.User{
			1: {ID: 1, Name: "Dimas", Email: "dimas@example.com"},
		},
		products: map[int64]model.Product{
			1: {ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
			2: {ID: 2, Name: "Mouse", Price: 75000, Stock: 3},
		},
		orders: make(map[int64]model.Order),
	}
}

func (s *stubOrderRepo) List(_ context.Context, _, _ int, status string, userID int64) ([]model.Order, int64, error) {
	if s.err != nil {
		return nil, 0, s.err
	}
	var out []model.Order
	for _, o := range s.orders {
		if status != "" && o.Status != status {
			continue
		}
		if userID > 0 && o.UserID != userID {
			continue
		}
		out = append(out, o)
	}
	return out, int64(len(out)), nil
}

func (s *stubOrderRepo) GetByID(_ context.Context, id int64) (model.Order, error) {
	if s.err != nil {
		return model.Order{}, s.err
	}
	o, ok := s.orders[id]
	if !ok {
		return model.Order{}, ErrOrderNotFound
	}
	return o, nil
}

func (s *stubOrderRepo) CreateOrderTx(_ context.Context, userID int64, items []CreateOrderItemInput) (model.Order, error) {
	if s.err != nil {
		return model.Order{}, s.err
	}
	user, ok := s.users[userID]
	if !ok {
		return model.Order{}, ErrUserNotFound
	}

	for _, item := range items {
		p, ok := s.products[item.ProductID]
		if !ok {
			return model.Order{}, &ProductNotFoundInOrderError{ProductID: item.ProductID}
		}
		if p.Stock < item.Quantity {
			return model.Order{}, &InsufficientStockError{
				ProductID:         p.ID,
				ProductName:       p.Name,
				AvailableStock:    p.Stock,
				RequestedQuantity: item.Quantity,
			}
		}
	}

	s.nextID++
	now := time.Now().UTC()
	var total int64
	orderItems := make([]model.OrderItem, 0, len(items))
	for _, item := range items {
		p := s.products[item.ProductID]
		p.Stock -= item.Quantity
		s.products[item.ProductID] = p

		subtotal := p.Price * int64(item.Quantity)
		total += subtotal
		orderItems = append(orderItems, model.OrderItem{
			OrderID:     s.nextID,
			ProductID:   p.ID,
			ProductName: p.Name,
			UnitPrice:   p.Price,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
		})
	}

	order := model.Order{
		ID:          s.nextID,
		OrderNumber: fmt.Sprintf("ORD-%s-%04d", now.Format("20060102"), s.nextID),
		UserID:      user.ID,
		User:        &user,
		Status:      model.OrderStatusCompleted,
		TotalAmount: total,
		Items:       orderItems,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.orders[order.ID] = order
	return order, nil
}

func (s *stubOrderRepo) CancelOrderTx(_ context.Context, orderID int64) (CancelOrderResult, error) {
	if s.err != nil {
		return CancelOrderResult{}, s.err
	}
	order, ok := s.orders[orderID]
	if !ok {
		return CancelOrderResult{}, ErrOrderNotFound
	}
	if order.Status == model.OrderStatusCancelled {
		return CancelOrderResult{
			ID:               order.ID,
			Status:           order.Status,
			CancelledAt:      order.CancelledAt,
			AlreadyCancelled: true,
		}, nil
	}

	now := time.Now().UTC()
	order.Status = model.OrderStatusCancelled
	order.CancelledAt = &now
	s.orders[order.ID] = order

	for _, item := range order.Items {
		p := s.products[item.ProductID]
		p.Stock += item.Quantity
		s.products[item.ProductID] = p
	}

	return CancelOrderResult{
		ID:               order.ID,
		Status:           model.OrderStatusCancelled,
		CancelledAt:      &now,
		AlreadyCancelled: false,
	}, nil
}

func TestOrderServiceValidationErrors(t *testing.T) {
	svc := NewOrderService(newStubOrderRepo())

	cases := []struct {
		name  string
		input CreateOrderInput
	}{
		{
			name:  "invalid user id",
			input: CreateOrderInput{UserID: 0, Items: []CreateOrderItemInput{{ProductID: 1, Quantity: 1}}},
		},
		{
			name:  "empty items",
			input: CreateOrderInput{UserID: 1, Items: nil},
		},
		{
			name:  "invalid product id",
			input: CreateOrderInput{UserID: 1, Items: []CreateOrderItemInput{{ProductID: 0, Quantity: 1}}},
		},
		{
			name:  "zero quantity",
			input: CreateOrderInput{UserID: 1, Items: []CreateOrderItemInput{{ProductID: 1, Quantity: 0}}},
		},
		{
			name:  "negative quantity",
			input: CreateOrderInput{UserID: 1, Items: []CreateOrderItemInput{{ProductID: 1, Quantity: -3}}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateOrder(context.Background(), tc.input)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}

func TestOrderServiceCreateAggregatesDuplicateProductsAndDeductsStock(t *testing.T) {
	repo := newStubOrderRepo()
	svc := NewOrderService(repo)

	detail, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		UserID: 1,
		Items: []CreateOrderItemInput{
			{ProductID: 1, Quantity: 2},
			{ProductID: 1, Quantity: 3},
			{ProductID: 2, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder() error: %v", err)
	}

	if detail.TotalItems != 6 {
		t.Fatalf("TotalItems = %d, want 6", detail.TotalItems)
	}
	if detail.TotalAmount != 5*150000+75000 {
		t.Fatalf("TotalAmount = %d, want %d", detail.TotalAmount, 5*150000+75000)
	}
	if len(detail.Items) != 2 {
		t.Fatalf("expected 2 aggregated items, got %d", len(detail.Items))
	}
	if repo.products[1].Stock != 5 || repo.products[2].Stock != 2 {
		t.Fatalf("unexpected remaining stock: p1=%d p2=%d", repo.products[1].Stock, repo.products[2].Stock)
	}
}

func TestOrderServiceCreateInsufficientStockNoPartialDeduction(t *testing.T) {
	repo := newStubOrderRepo()
	svc := NewOrderService(repo)

	_, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		UserID: 1,
		Items: []CreateOrderItemInput{
			{ProductID: 1, Quantity: 4},
			{ProductID: 2, Quantity: 10}, // exceeds stock 3
		},
	})

	var stockErr *InsufficientStockError
	if !errors.As(err, &stockErr) {
		t.Fatalf("expected InsufficientStockError, got %v", err)
	}
	if stockErr.ProductID != 2 || stockErr.AvailableStock != 3 || stockErr.RequestedQuantity != 10 {
		t.Fatalf("unexpected stock error details: %+v", stockErr)
	}
	if repo.products[1].Stock != 10 || repo.products[2].Stock != 3 {
		t.Fatalf("stock changed on failed order: p1=%d p2=%d", repo.products[1].Stock, repo.products[2].Stock)
	}
}

func TestOrderServiceCancelIdempotentAndNotFound(t *testing.T) {
	repo := newStubOrderRepo()
	svc := NewOrderService(repo)

	created, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		UserID: 1,
		Items:  []CreateOrderItemInput{{ProductID: 1, Quantity: 4}},
	})
	if err != nil {
		t.Fatalf("CreateOrder() error: %v", err)
	}
	if repo.products[1].Stock != 6 {
		t.Fatalf("expected stock 6 after order, got %d", repo.products[1].Stock)
	}

	firstCancel, err := svc.CancelOrder(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("first CancelOrder() error: %v", err)
	}
	if firstCancel.AlreadyCancelled || firstCancel.Status != model.OrderStatusCancelled {
		t.Fatalf("unexpected first cancel result: %+v", firstCancel)
	}
	if repo.products[1].Stock != 10 {
		t.Fatalf("expected stock restored to 10, got %d", repo.products[1].Stock)
	}

	secondCancel, err := svc.CancelOrder(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("second CancelOrder() error: %v", err)
	}
	if !secondCancel.AlreadyCancelled || secondCancel.Status != model.OrderStatusCancelled {
		t.Fatalf("unexpected second cancel result: %+v", secondCancel)
	}
	if repo.products[1].Stock != 10 {
		t.Fatalf("stock restored twice! got %d, want 10", repo.products[1].Stock)
	}

	_, err = svc.CancelOrder(context.Background(), 999)
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("expected ErrOrderNotFound, got %v", err)
	}
}

func TestOrderServiceListAndGet(t *testing.T) {
	repo := newStubOrderRepo()
	svc := NewOrderService(repo)

	created, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		UserID: 1,
		Items:  []CreateOrderItemInput{{ProductID: 1, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("CreateOrder() error: %v", err)
	}

	listRes, err := svc.ListOrders(context.Background(), OrderListQuery{Status: "completed"})
	if err != nil {
		t.Fatalf("ListOrders() error: %v", err)
	}
	if listRes.Total != 1 || len(listRes.Items) != 1 || listRes.Items[0].TotalItems != 2 {
		t.Fatalf("unexpected list result: %+v", listRes)
	}

	if _, err := svc.ListOrders(context.Background(), OrderListQuery{Status: "INVALID"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid status, got %v", err)
	}

	detail, err := svc.GetOrder(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("GetOrder() error: %v", err)
	}
	if detail.ID != created.ID || detail.User == nil || detail.User.Name != "Dimas" {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}
