package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load env (simple)
	cfg := LoadConfigFromEnv()

	// DB connect
	db, err := NewDB(cfg)
	if err != nil {
		log.Fatalf("db connect failed: %v", err)
	}
	defer db.Close()

	// initialize services / handlers
	repo := NewSQLRepo(db)
	authService := NewAuthService(repo, cfg)
	api := NewAPI(repo, authService, cfg)

	// Gin setup
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(RequestLogger())
	router.Use(SecurityHeaders())
	router.Use(corsMiddleware()) // simple CORS, adjust for prod
	router.Use(RequestTimeout(time.Duration(cfg.RequestTimeoutSeconds) * time.Second))
	router.Use(RateLimitMiddleware(cfg)) // rate limiter

	// Routes
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api.RegisterRoutes(router) // registers /api/*

	// Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	log.Printf("starting server at %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen:%v\n", err)
	}
}
