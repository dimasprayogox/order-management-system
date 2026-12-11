package handler

import (
	"errors"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/service"
	"order-management/pkg/response"
)

// ProductHandler handles HTTP endpoints for product and stock management.
type ProductHandler struct {
	service *service.ProductService
}

// NewProductHandler constructs a ProductHandler with the given ProductService.
func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{service: productService}
}

type productRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Price       *int64  `json:"price"`
	Stock       *int    `json:"stock"`
}

// List handles GET /api/v1/products with optional page, limit, and search query params.
func (h *ProductHandler) List(c fiber.Ctx) error {
	page, err := parseOptionalPositiveInt(c.Query("page"), "page")
	if err != nil {
		return response.BadRequest(c, "INVALID_QUERY_PARAM", err.Error(), nil)
	}
	limit, err := parseOptionalPositiveInt(c.Query("limit"), "limit")
	if err != nil {
		return response.BadRequest(c, "INVALID_QUERY_PARAM", err.Error(), nil)
	}

	res, err := h.service.ListProducts(c.Context(), service.ProductListQuery{
		Page:   page,
		Limit:  limit,
		Search: c.Query("search"),
	})
	if err != nil {
		return handleProductError(c, "list products", err)
	}

	return response.Paginated(c, res.Items, response.NewMeta(res.Page, res.Limit, res.Total))
}

// GetByID handles GET /api/v1/products/:id.
func (h *ProductHandler) GetByID(c fiber.Ctx) error {
	id, err := parsePositiveID(c.Params("id"), "product")
	if err != nil {
		return response.BadRequest(c, "INVALID_PRODUCT_ID", err.Error(), nil)
	}

	product, err := h.service.GetProduct(c.Context(), id)
	if err != nil {
		return handleProductError(c, "get product", err)
	}

	return response.OK(c, product, "")
}

// Create handles POST /api/v1/products.
func (h *ProductHandler) Create(c fiber.Ctx) error {
	var req productRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "INVALID_REQUEST_BODY", "Invalid JSON request body", nil)
	}

	product, err := h.service.CreateProduct(c.Context(), service.CreateProductInput{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		return handleProductError(c, "create product", err)
	}

	return response.Created(c, product, "Product created successfully")
}

// Update handles PUT /api/v1/products/:id.
func (h *ProductHandler) Update(c fiber.Ctx) error {
	id, err := parsePositiveID(c.Params("id"), "product")
	if err != nil {
		return response.BadRequest(c, "INVALID_PRODUCT_ID", err.Error(), nil)
	}

	var req productRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.BadRequest(c, "INVALID_REQUEST_BODY", "Invalid JSON request body", nil)
	}

	product, err := h.service.UpdateProduct(c.Context(), id, service.UpdateProductInput{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		return handleProductError(c, "update product", err)
	}

	return response.OK(c, product, "Product updated successfully")
}

func handleProductError(c fiber.Ctx, action string, err error) error {
	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		return response.BadRequest(c, valErr.Code, valErr.Message, valErr.Details)
	}
	if errors.Is(err, service.ErrProductNotFound) {
		return response.NotFound(c, "PRODUCT_NOT_FOUND", "Product not found")
	}

	log.Printf("[ERROR] %s: %v", action, err)
	return response.InternalError(c, "Failed to process product request")
}

func parsePositiveID(raw, label string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("Invalid " + label + " ID")
	}
	return id, nil
}

func parseOptionalPositiveInt(raw, field string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, errors.New(field + " must be a positive integer")
	}
	return val, nil
}
