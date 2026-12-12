package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"order-management/internal/config"
	"order-management/internal/database"
	"order-management/internal/handler"
	"order-management/internal/middleware"
	"order-management/internal/router"
	"order-management/internal/service"
	"order-management/migrations"
)

func main() {
	log.SetFlags(log.LstdFlags)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[ERROR] load config: %v", err)
	}
	log.Printf("[INFO] configuration loaded (env=%s, port=%s, rate_limit=%d/%s)", cfg.AppEnv, cfg.AppPort, cfg.RateLimitMax, cfg.RateLimitWindow)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("[ERROR] connect database: %v", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("[ERROR] close database: %v", err)
		}
	}()
	log.Println("[INFO] PostgreSQL connected (healthy)")

	applied, err := database.MigrateUp(ctx, db, migrations.Files)
	if err != nil {
		log.Fatalf("[ERROR] run migrations: %v", err)
	}
	if len(applied) > 0 {
		log.Printf("[INFO] applied migrations: %v", applied)
	} else {
		log.Println("[INFO] database migrations are up to date")
	}

	userRepo := service.NewGORMUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	productRepo := service.NewGORMProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	orderRepo := service.NewGORMOrderRepository(db)
	orderService := service.NewOrderService(orderRepo)
	orderHandler := handler.NewOrderHandler(orderService)

	app := newApp(cfg, router.Dependencies{
		PingDB: func(pingCtx context.Context) error {
			return database.Ping(pingCtx, db)
		},
		UserRepo:       userRepo,
		OrderRepo:      orderRepo,
		UserHandler:    userHandler,
		ProductHandler: productHandler,
		OrderHandler:   orderHandler,
	})

	registerLifecycleHooks(app, cfg)

	err = app.Listen(":"+cfg.AppPort, fiber.ListenConfig{
		GracefulContext: ctx,
		ShutdownTimeout: 10 * time.Second,
	})
	if err != nil {
		log.Fatalf("[ERROR] start server: %v", err)
	}
}

func newApp(cfg config.Config, deps router.Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "Order Management API",
		ErrorHandler: router.ErrorHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	})

	middleware.Register(app, cfg)
	router.Setup(app, deps)

	return app
}

func registerLifecycleHooks(app *fiber.App, cfg config.Config) {
	healthURL := fmt.Sprintf("http://localhost:%s/api/health", cfg.AppPort)

	app.Hooks().OnPreStartupMessage(func(sm *fiber.PreStartupMessageData) error {
		sm.AddInfo("status", "API Status", "healthy")
		sm.AddInfo("database", "Database", "healthy")
		sm.AddInfo("health", "Health Check", healthURL)
		return nil
	})

	app.Hooks().OnListen(func(ld fiber.ListenData) error {
		log.Printf("[INFO] API is healthy and listening on http://localhost:%s (health: %s)", ld.Port, healthURL)
		return nil
	})

	app.Hooks().OnPreShutdown(func() error {
		log.Println("[INFO] shutting down server...")
		return nil
	})

	app.Hooks().OnPostShutdown(func(err error) error {
		if err != nil {
			log.Printf("[ERROR] server shutdown finished with error: %v", err)
		} else {
			log.Println("[INFO] server stopped gracefully")
		}
		return nil
	})
}
