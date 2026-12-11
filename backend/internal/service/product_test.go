package service

import (
	"context"
	"errors"
	"testing"

	"order-management/internal/model"
)

type stubProductRepo struct {
	products []model.Product
	byID     map[int64]model.Product
	nextID   int64
	err      error
}

func (s *stubProductRepo) List(_ context.Context, _, _ int, _ string) ([]model.Product, int64, error) {
	if s.err != nil {
		return nil, 0, s.err
	}
	return s.products, int64(len(s.products)), nil
}

func (s *stubProductRepo) GetByID(_ context.Context, id int64) (model.Product, error) {
	if s.err != nil {
		return model.Product{}, s.err
	}
	p, ok := s.byID[id]
	if !ok {
		return model.Product{}, ErrProductNotFound
	}
	return p, nil
}

func (s *stubProductRepo) Create(_ context.Context, product *model.Product) error {
	if s.err != nil {
		return s.err
	}
	s.nextID++
	product.ID = s.nextID
	if s.byID == nil {
		s.byID = make(map[int64]model.Product)
	}
	s.byID[product.ID] = *product
	return nil
}

func (s *stubProductRepo) Update(_ context.Context, id int64, name string, description *string, price int64, stock int) (model.Product, error) {
	if s.err != nil {
		return model.Product{}, s.err
	}
	p, ok := s.byID[id]
	if !ok {
		return model.Product{}, ErrProductNotFound
	}
	p.Name = name
	p.Description = description
	p.Price = price
	p.Stock = stock
	s.byID[id] = p
	return p, nil
}

func int64Ptr(v int64) *int64 { return &v }
func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }

func TestProductServiceCreateValid(t *testing.T) {
	svc := NewProductService(&stubProductRepo{})

	item, err := svc.CreateProduct(context.Background(), CreateProductInput{
		Name:        "  Webcam  ",
		Description: strPtr("  1080p webcam  "),
		Price:       int64Ptr(350000),
		Stock:       intPtr(0),
	})
	if err != nil {
		t.Fatalf("CreateProduct() error: %v", err)
	}
	if item.ID != 1 || item.Name != "Webcam" || item.Price != 350000 || item.Stock != 0 {
		t.Fatalf("unexpected created product: %+v", item)
	}
	if item.Description == nil || *item.Description != "1080p webcam" {
		t.Fatalf("unexpected description: %v", item.Description)
	}
}

func TestProductServiceCreateValidationErrors(t *testing.T) {
	svc := NewProductService(&stubProductRepo{})

	cases := []struct {
		name  string
		input CreateProductInput
	}{
		{
			name: "empty name",
			input: CreateProductInput{
				Name:  "   ",
				Price: int64Ptr(10000),
				Stock: intPtr(5),
			},
		},
		{
			name: "zero price",
			input: CreateProductInput{
				Name:  "Mouse",
				Price: int64Ptr(0),
				Stock: intPtr(5),
			},
		},
		{
			name: "negative price",
			input: CreateProductInput{
				Name:  "Mouse",
				Price: int64Ptr(-5000),
				Stock: intPtr(5),
			},
		},
		{
			name: "missing price",
			input: CreateProductInput{
				Name:  "Mouse",
				Stock: intPtr(5),
			},
		},
		{
			name: "negative stock",
			input: CreateProductInput{
				Name:  "Mouse",
				Price: int64Ptr(5000),
				Stock: intPtr(-1),
			},
		},
		{
			name: "missing stock",
			input: CreateProductInput{
				Name:  "Mouse",
				Price: int64Ptr(5000),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateProduct(context.Background(), tc.input)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}

func TestProductServiceUpdateSuccessAndNotFound(t *testing.T) {
	svc := NewProductService(&stubProductRepo{
		byID: map[int64]model.Product{
			1: {ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
	})

	updated, err := svc.UpdateProduct(context.Background(), 1, UpdateProductInput{
		Name:        "Mechanical Keyboard",
		Description: strPtr("RGB switches"),
		Price:       int64Ptr(175000),
		Stock:       intPtr(25),
	})
	if err != nil {
		t.Fatalf("UpdateProduct() error: %v", err)
	}
	if updated.Name != "Mechanical Keyboard" || updated.Price != 175000 || updated.Stock != 25 {
		t.Fatalf("unexpected updated product: %+v", updated)
	}

	_, err = svc.UpdateProduct(context.Background(), 999, UpdateProductInput{
		Name:  "Ghost",
		Price: int64Ptr(10000),
		Stock: intPtr(1),
	})
	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductServiceGetAndList(t *testing.T) {
	svc := NewProductService(&stubProductRepo{
		products: []model.Product{
			{ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
		byID: map[int64]model.Product{
			1: {ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
	})

	listRes, err := svc.ListProducts(context.Background(), ProductListQuery{Page: 0, Limit: 500, Search: " key "})
	if err != nil {
		t.Fatalf("ListProducts() error: %v", err)
	}
	if listRes.Page != 1 || listRes.Limit != maxProductLimit || listRes.Total != 1 || len(listRes.Items) != 1 {
		t.Fatalf("unexpected list result: %+v", listRes)
	}

	item, err := svc.GetProduct(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetProduct() error: %v", err)
	}
	if item.ID != 1 || item.Name != "Keyboard" {
		t.Fatalf("unexpected product: %+v", item)
	}

	_, err = svc.GetProduct(context.Background(), 404)
	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
