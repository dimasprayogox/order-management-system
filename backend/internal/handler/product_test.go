package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/model"
	"order-management/internal/service"
	"order-management/pkg/response"
)

type stubProductRepository struct {
	products []model.Product
	byID     map[int64]model.Product
	nextID   int64
	err      error
}

func (s *stubProductRepository) List(_ context.Context, _, _ int, _ string) ([]model.Product, int64, error) {
	if s.err != nil {
		return nil, 0, s.err
	}
	return s.products, int64(len(s.products)), nil
}

func (s *stubProductRepository) GetByID(_ context.Context, id int64) (model.Product, error) {
	if s.err != nil {
		return model.Product{}, s.err
	}
	p, ok := s.byID[id]
	if !ok {
		return model.Product{}, service.ErrProductNotFound
	}
	return p, nil
}

func (s *stubProductRepository) Create(_ context.Context, product *model.Product) error {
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

func (s *stubProductRepository) Update(_ context.Context, id int64, name string, description *string, price int64, stock int) (model.Product, error) {
	if s.err != nil {
		return model.Product{}, s.err
	}
	p, ok := s.byID[id]
	if !ok {
		return model.Product{}, service.ErrProductNotFound
	}
	p.Name = name
	p.Description = description
	p.Price = price
	p.Stock = stock
	s.byID[id] = p
	return p, nil
}

func newTestProductApp(repo service.ProductRepository) *fiber.App {
	h := NewProductHandler(service.NewProductService(repo))
	app := fiber.New()
	app.Get("/api/v1/products", h.List)
	app.Post("/api/v1/products", h.Create)
	app.Get("/api/v1/products/:id", h.GetByID)
	app.Put("/api/v1/products/:id", h.Update)
	return app
}

func TestProductHandlerCRUDEndpoints(t *testing.T) {
	repo := &stubProductRepository{
		products: []model.Product{
			{ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
		byID: map[int64]model.Product{
			1: {ID: 1, Name: "Keyboard", Price: 150000, Stock: 10},
		},
		nextID: 1,
	}
	app := newTestProductApp(repo)

	// List products
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/products?page=1&limit=10", nil))
	if err != nil {
		t.Fatalf("GET /products failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()

	// Create product
	createBody := bytes.NewBufferString(`{"name":"Webcam","description":"1080p","price":350000,"stock":12}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/products", createBody)
	createReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(createReq)
	if err != nil {
		t.Fatalf("POST /products failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /products status = %d, want 201", resp.StatusCode)
	}
	resp.Body.Close()

	// Get created product
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/products/2", nil))
	if err != nil {
		t.Fatalf("GET /products/2 failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products/2 status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()

	// Update product & stock
	updateBody := bytes.NewBufferString(`{"name":"Webcam HD","description":"Updated","price":375000,"stock":0}`)
	updateReq := httptest.NewRequest(http.MethodPut, "/api/v1/products/2", updateBody)
	updateReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(updateReq)
	if err != nil {
		t.Fatalf("PUT /products/2 failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /products/2 status = %d, want 200", resp.StatusCode)
	}

	var updatedResp struct {
		Data service.ProductItem `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&updatedResp); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updatedResp.Data.Stock != 0 || updatedResp.Data.Price != 375000 {
		t.Fatalf("unexpected updated product: %+v", updatedResp.Data)
	}
}

func TestProductHandlerErrorCases(t *testing.T) {
	app := newTestProductApp(&stubProductRepository{byID: map[int64]model.Product{}})

	// Invalid ID
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/products/abc", nil))
	if err != nil {
		t.Fatalf("GET /products/abc failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	resp.Body.Close()

	// Invalid query param
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/products?page=-1", nil))
	if err != nil {
		t.Fatalf("GET /products?page=-1 failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	resp.Body.Close()

	// Not found
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/products/99", nil))
	if err != nil {
		t.Fatalf("GET /products/99 failed: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	resp.Body.Close()

	// Validation failure
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{"name":"","price":0,"stock":-2}`))
	badReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(badReq)
	if err != nil {
		t.Fatalf("POST invalid product failed: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	resp.Body.Close()

	// Internal DB error hidden
	errApp := newTestProductApp(&stubProductRepository{err: errors.New("pq: fatal internal sql error")})
	resp, err = errApp.Test(httptest.NewRequest(http.MethodGet, "/api/v1/products", nil))
	if err != nil {
		t.Fatalf("GET /products error case failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", resp.StatusCode)
	}
	var errBody response.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode 500 body: %v", err)
	}
	if errBody.Error.Code != "INTERNAL_SERVER_ERROR" {
		t.Fatalf("unexpected error code: %+v", errBody)
	}
}
