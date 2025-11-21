package main

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Repo interface {
	CreateUser(ctx context.Context, u *User) error
	FindUserByEmail(ctx context.Context, email string) (*User, error)
	CreateExpense(ctx context.Context, e *Expense) error
	ListExpensesByUser(ctx context.Context, userId int64, limit int) ([]Expense, error)
}

type SQLRepo struct {
	db *sqlx.DB
}

func NewSQLRepo(db *sqlx.DB) *SQLRepo { return &SQLRepo{db: db} }

func (r *SQLRepo) CreateUser(ctx context.Context, u *User) error {
	query := `INSERT INTO Users (FullName, Email, PasswordHash) VALUES (@p1,@p2,@p3); SELECT SCOPE_IDENTITY() AS Id`
	var id float64
	err := r.db.GetContext(ctx, &id, query, u.FullName, u.Email, u.PasswordHash)
	if err != nil {
		return err
	}
	u.ID = int64(id)
	return nil
}

func (r *SQLRepo) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.db.GetContext(ctx, &u, "SELECT Id, FullName, Email, PasswordHash, CreatedAt FROM Users WHERE Email=@p1", email)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepo) CreateExpense(ctx context.Context, e *Expense) error {
	query := `INSERT INTO Expenses (UserId, CategoryId, Amount, Note) VALUES (@p1,@p2,@p3,@p4); SELECT SCOPE_IDENTITY() AS Id`
	var id float64
	err := r.db.GetContext(ctx, &id, query, e.UserId, e.CategoryId, e.Amount, e.Note)
	if err != nil {
		return err
	}
	e.ID = int64(id)
	return nil
}

func (r *SQLRepo) ListExpensesByUser(ctx context.Context, userId int64, limit int) ([]Expense, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	var expenses []Expense
	err := r.db.SelectContext(ctx, &expenses, "SELECT Id, UserId, CategoryId, Amount, Note, CreatedAt FROM Expenses WHERE UserId=@p1 ORDER BY CreatedAt DESC OFFSET 0 ROWS FETCH NEXT @p2 ROWS ONLY", userId, limit)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}
