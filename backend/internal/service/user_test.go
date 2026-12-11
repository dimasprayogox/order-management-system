package service

import (
	"context"
	"errors"
	"testing"

	"order-management/internal/model"
)

type stubUserRepo struct {
	users []model.User
	err   error
}

func (s *stubUserRepo) List(context.Context) ([]model.User, error) {
	return s.users, s.err
}

func TestUserServiceListUsers(t *testing.T) {
	svc := NewUserService(&stubUserRepo{
		users: []model.User{
			{ID: 1, Name: "Dimas", Email: "dimas@example.com"},
			{ID: 2, Name: "Andi", Email: "andi@example.com"},
		},
	})

	items, err := svc.ListUsers(context.Background())
	if err != nil {
		t.Fatalf("ListUsers() error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 users, got %d", len(items))
	}
	if items[0].ID != 1 || items[0].Name != "Dimas" || items[0].Email != "dimas@example.com" {
		t.Fatalf("unexpected first user: %+v", items[0])
	}
}

func TestUserServiceListUsersEmptyReturnsNonNilSlice(t *testing.T) {
	svc := NewUserService(&stubUserRepo{})

	items, err := svc.ListUsers(context.Background())
	if err != nil {
		t.Fatalf("ListUsers() error: %v", err)
	}
	if items == nil || len(items) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", items)
	}
}

func TestUserServiceListUsersPropagatesError(t *testing.T) {
	wantErr := errors.New("db failure")
	svc := NewUserService(&stubUserRepo{err: wantErr})

	_, err := svc.ListUsers(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
}
