package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"order-management/internal/model"
)

// UserItem represents a user summary returned for customer selection.
type UserItem struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// UserRepository defines persistence operations needed by UserService.
type UserRepository interface {
	List(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id int64) (model.User, error)
}

// GORMUserRepository implements UserRepository using GORM.
type GORMUserRepository struct {
	db *gorm.DB
}

// NewGORMUserRepository constructs a GORM-backed UserRepository.
func NewGORMUserRepository(db *gorm.DB) *GORMUserRepository {
	return &GORMUserRepository{db: db}
}

// List returns all users ordered by ID ascending.
func (r *GORMUserRepository) List(ctx context.Context) ([]model.User, error) {
	var users []model.User
	if err := r.db.WithContext(ctx).
		Select("id", "name", "email", "role").
		Order("id ASC").
		Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// GetByID retrieves a single user by ID.
func (r *GORMUserRepository) GetByID(ctx context.Context, id int64) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).
		Select("id", "name", "email", "role").
		First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// UserService provides user-related application use cases.
type UserService struct {
	repo UserRepository
}

// NewUserService constructs a UserService with the given repository.
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// ListUsers retrieves all available users formatted for API responses.
func (s *UserService) ListUsers(ctx context.Context) ([]UserItem, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]UserItem, 0, len(users))
	for _, u := range users {
		items = append(items, UserItem{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
			Role:  u.Role,
		})
	}
	return items, nil
}
