package main

import (
	"context"
	"log"

	"wms/internal/auth"
	"wms/internal/auth/providers"
	"wms/internal/config"
	"wms/internal/database"
	"wms/internal/handler"
	"wms/internal/repository"
	"wms/internal/router"
	"wms/internal/telemetry"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	fiberCors "github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	cfg := config.Load()
	validate := validator.New()

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	users := repository.NewGormUserRepository(db)
	sessions := repository.NewGormSessionRepository(db)
	products := repository.NewGormProductRepository(db)

	shutdownTelemetry, err := telemetry.Init(telemetry.Config{
		ServiceName: "wms-backend",
		Endpoint:    "http://otel-collector:4318",
		Protocol:    "http/protobuf",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = shutdownTelemetry(context.Background())
	}()

	auth.ConfigureGoth(cfg)
	seedDemoUser(context.Background(), users)

	authService := auth.NewService(cfg, users, sessions)

	app := fiber.New(fiber.Config{
		AppName: "wms",
	})
	app.Use(telemetry.FiberMiddleware())

	corsConfig := fiberCors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Authorization",
		AllowCredentials: true,
	}

	authHandler := handler.NewAuthHandler(authService, users, validate)
	healthHandler := handler.NewHealthHandler()
	productHandler := handler.NewProductHandler(products, validate)

	app.Use(fiberCors.New(corsConfig))

	router.Register(app, router.Dependencies{
		Auth:    authHandler,
		Health:  healthHandler,
		Product: productHandler,
	})

	log.Printf("wms backend listening on :%s", cfg.AppPort)
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}

func seedDemoUser(ctx context.Context, users repository.UserRepository) {
	user, err := providers.NewPasswordUser("admin", "admin@wms.local", "Password123!", "Admin")
	if err != nil {
		return
	}
	_ = users.Create(ctx, user)
}
