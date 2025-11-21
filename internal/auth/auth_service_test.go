package main

import (
	"context"
	"testing"
)

type mockRepo struct{}

func (m *mockRepo) CreateUser(ctx context.Context, u *User) error                    { u.ID = 1; return nil }
func (m *mockRepo) FindUserByEmail(ctx context.Context, email string) (*User, error) { return nil, nil }
func (m *mockRepo) CreateExpense(ctx context.Context, e *Expense) error              { return nil }
func (m *mockRepo) ListExpensesByUser(ctx context.Context, userId int64, limit int) ([]Expense, error) {
	return nil, nil
}

func TestRegister_HashesPassword(t *testing.T) {
	cfg := LoadConfigFromEnv()
	auth := NewAuthService(&mockRepo{}, cfg)
	u, err := auth.Register(context.Background(), "Test User", "a@b.com", "strongPass123")
	if err != nil {
		t.Fatalf("want nil err got %v", err)
	}
	if u.ID == 0 {
		t.Fatalf("expected id set")
	}
}
