package main

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type API struct {
	repo     Repo
	auth     *AuthService
	cfg      Config
	validate *validator.Validate
}

func NewAPI(r Repo, a *AuthService, cfg Config) *API {
	return &API{repo: r, auth: a, cfg: cfg, validate: validator.New()}
}

func (api *API) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api")
	{
		v1.POST("/register", api.Register)
		v1.POST("/login", api.Login)

		// protected routes
		protected := v1.Group("/")
		protected.Use(JWTMiddleware(api.cfg.JWTSecret))
		{
			protected.POST("/expenses", api.CreateExpense)
			protected.GET("/expenses", api.ListExpenses)
		}
	}
}

// Request DTOs
type RegisterReq struct {
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

func (api *API) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	if err := api.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	u, err := api.auth.Register(ctx, req.FullName, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": u.ID, "email": u.Email})
}

type LoginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (api *API) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	if err := api.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	token, err := api.auth.Authenticate(ctx, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": token})
}

// Expense DTO
type CreateExpenseReq struct {
	CategoryId *int64  `json:"category_id"`
	Amount     float64 `json:"amount" validate:"required,gt=0"`
	Note       string  `json:"note"`
}

func (api *API) CreateExpense(c *gin.Context) {
	var req CreateExpenseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	if err := api.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// get user id from context (set by JWT middleware)
	uidAny, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	userID := uidAny.(int64)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exp := &Expense{
		UserId: userID,
		Amount: req.Amount,
		Note:   req.Note,
	}
	if req.CategoryId != nil {
		exp.CategoryId = *req.CategoryId
	}
	if err := api.repo.CreateExpense(ctx, exp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create expense"})
		return
	}
	c.JSON(http.StatusCreated, exp)
}

func (api *API) ListExpenses(c *gin.Context) {
	uidAny := c.GetInt64("user_id")
	if uidAny == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	limitStr := c.Query("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	expenses, err := api.repo.ListExpensesByUser(ctx, uidAny, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch"})
		return
	}
	c.JSON(http.StatusOK, expenses)
}
