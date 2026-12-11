package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"order-management/internal/model"
)

const (
	defaultProductPage  = 1
	defaultProductLimit = 10
	maxProductLimit     = 100
	maxProductNameLen   = 150
)

var (
	// ErrProductNotFound indicates the requested product does not exist.
	ErrProductNotFound = errors.New("product not found")
	// ErrValidation indicates an input validation failure with a structured code and field details.
	ErrValidation = errors.New("validation error")
)

// ValidationError carries structured API validation details without depending on HTTP types.
type ValidationError struct {
	Code    string
	Message string
	Details map[string]any
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// ProductItem represents a product returned by product endpoints.
type ProductItem struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Price       int64     `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductListQuery defines pagination and search filters for listing products.
type ProductListQuery struct {
	Page   int
	Limit  int
	Search string
}

// ProductListResult holds paginated products and the total matching count.
type ProductListResult struct {
	Items []ProductItem
	Page  int
	Limit int
	Total int64
}

// CreateProductInput holds validated fields for creating a product.
type CreateProductInput struct {
	Name        string
	Description *string
	Price       *int64
	Stock       *int
}

// UpdateProductInput holds validated fields for updating a product and its stock.
type UpdateProductInput struct {
	Name        string
	Description *string
	Price       *int64
	Stock       *int
}

// ProductRepository defines persistence operations needed by ProductService.
type ProductRepository interface {
	List(ctx context.Context, page, limit int, search string) ([]model.Product, int64, error)
	GetByID(ctx context.Context, id int64) (model.Product, error)
	Create(ctx context.Context, product *model.Product) error
	Update(ctx context.Context, id int64, name string, description *string, price int64, stock int) (model.Product, error)
}

// GORMProductRepository implements ProductRepository using GORM.
type GORMProductRepository struct {
	db *gorm.DB
}

// NewGORMProductRepository constructs a GORM-backed ProductRepository.
func NewGORMProductRepository(db *gorm.DB) *GORMProductRepository {
	return &GORMProductRepository{db: db}
}

// List returns paginated products matching the optional search query and total row count.
func (r *GORMProductRepository) List(ctx context.Context, page, limit int, search string) ([]model.Product, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Product{})
	if search != "" {
		pattern := "%" + search + "%"
		query = query.Where("name ILIKE ? OR COALESCE(description, '') ILIKE ?", pattern, pattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []model.Product
	offset := (page - 1) * limit
	if err := query.Order("id ASC").Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetByID retrieves a single product by primary key.
func (r *GORMProductRepository) GetByID(ctx context.Context, id int64) (model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Product{}, ErrProductNotFound
	}
	if err != nil {
		return model.Product{}, err
	}
	return product, nil
}

// Create inserts a new product record.
func (r *GORMProductRepository) Create(ctx context.Context, product *model.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// Update atomically updates a product's details and stock in a single SQL UPDATE statement.
func (r *GORMProductRepository) Update(ctx context.Context, id int64, name string, description *string, price int64, stock int) (model.Product, error) {
	var updated model.Product
	result := r.db.WithContext(ctx).
		Model(&updated).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"name":        name,
			"description": description,
			"price":       price,
			"stock":       stock,
			"updated_at":  time.Now().UTC(),
		})
	if result.Error != nil {
		return model.Product{}, result.Error
	}
	if result.RowsAffected == 0 {
		return model.Product{}, ErrProductNotFound
	}
	return updated, nil
}

// ProductService provides product and stock management business logic.
type ProductService struct {
	repo ProductRepository
}

// NewProductService constructs a ProductService with the given repository.
func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// ListProducts returns a paginated list of products filtered by search text.
func (s *ProductService) ListProducts(ctx context.Context, q ProductListQuery) (ProductListResult, error) {
	page := q.Page
	if page <= 0 {
		page = defaultProductPage
	}

	limit := q.Limit
	if limit <= 0 {
		limit = defaultProductLimit
	} else if limit > maxProductLimit {
		limit = maxProductLimit
	}

	search := strings.TrimSpace(q.Search)

	products, total, err := s.repo.List(ctx, page, limit, search)
	if err != nil {
		return ProductListResult{}, err
	}

	items := make([]ProductItem, 0, len(products))
	for _, p := range products {
		items = append(items, toProductItem(p))
	}

	return ProductListResult{
		Items: items,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

// GetProduct retrieves a single product by ID.
func (s *ProductService) GetProduct(ctx context.Context, id int64) (ProductItem, error) {
	if id <= 0 {
		return ProductItem{}, &ValidationError{
			Code:    "INVALID_PRODUCT_ID",
			Message: "Product ID must be a positive integer",
		}
	}

	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ProductItem{}, err
	}
	return toProductItem(product), nil
}

// CreateProduct validates input and creates a new product.
func (s *ProductService) CreateProduct(ctx context.Context, input CreateProductInput) (ProductItem, error) {
	name, desc, price, stock, err := validateProductFields(input.Name, input.Description, input.Price, input.Stock)
	if err != nil {
		return ProductItem{}, err
	}

	product := &model.Product{
		Name:        name,
		Description: desc,
		Price:       price,
		Stock:       stock,
	}
	if err := s.repo.Create(ctx, product); err != nil {
		return ProductItem{}, err
	}
	return toProductItem(*product), nil
}

// UpdateProduct validates input and updates an existing product and its stock.
func (s *ProductService) UpdateProduct(ctx context.Context, id int64, input UpdateProductInput) (ProductItem, error) {
	if id <= 0 {
		return ProductItem{}, &ValidationError{
			Code:    "INVALID_PRODUCT_ID",
			Message: "Product ID must be a positive integer",
		}
	}

	name, desc, price, stock, err := validateProductFields(input.Name, input.Description, input.Price, input.Stock)
	if err != nil {
		return ProductItem{}, err
	}

	updated, err := s.repo.Update(ctx, id, name, desc, price, stock)
	if err != nil {
		return ProductItem{}, err
	}
	return toProductItem(updated), nil
}

func validateProductFields(rawName string, rawDesc *string, rawPrice *int64, rawStock *int) (string, *string, int64, int, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return "", nil, 0, 0, &ValidationError{
			Code:    "VALIDATION_ERROR",
			Message: "Product name is required",
			Details: map[string]any{"field": "name"},
		}
	}
	if len(name) > maxProductNameLen {
		return "", nil, 0, 0, &ValidationError{
			Code:    "VALIDATION_ERROR",
			Message: "Product name must be at most 150 characters",
			Details: map[string]any{"field": "name", "max_length": maxProductNameLen},
		}
	}

	if rawPrice == nil || *rawPrice <= 0 {
		return "", nil, 0, 0, &ValidationError{
			Code:    "VALIDATION_ERROR",
			Message: "Product price must be greater than zero",
			Details: map[string]any{"field": "price"},
		}
	}

	if rawStock == nil || *rawStock < 0 {
		return "", nil, 0, 0, &ValidationError{
			Code:    "VALIDATION_ERROR",
			Message: "Product stock must be zero or greater",
			Details: map[string]any{"field": "stock"},
		}
	}

	var desc *string
	if rawDesc != nil {
		trimmed := strings.TrimSpace(*rawDesc)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	return name, desc, *rawPrice, *rawStock, nil
}

func toProductItem(p model.Product) ProductItem {
	return ProductItem{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
