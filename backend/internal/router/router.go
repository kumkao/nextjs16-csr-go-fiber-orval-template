package router

import (
	"wms/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

type Dependencies struct {
	Auth    *handler.AuthHandler
	Health  *handler.HealthHandler
	Product *handler.ProductHandler
}

func Register(app *fiber.App, deps Dependencies) {
	app.Get("/healthz", deps.Health.Check)
	app.Get("/docs", swagger.New(swagger.Config{URL: "/docs/swagger.json"}))
	app.Get("/docs/*", swagger.New(swagger.Config{URL: "/docs/swagger.json"}))
	app.Get("/docs/swagger.json", func(c *fiber.Ctx) error {
		return c.SendFile("docs/swagger.json")
	})
	app.Post("/api/v1/auth/register", deps.Auth.Register)
	app.Post("/api/v1/auth/login", deps.Auth.Login)
	app.Get("/api/v1/auth/oauth/:provider", deps.Auth.OAuthLogin)
	app.Get("/api/v1/auth/oauth/:provider/callback", deps.Auth.OAuthCallback)
	app.Post("/api/v1/auth/refresh", deps.Auth.Refresh)
	app.Delete("/api/v1/auth/logout", deps.Auth.Logout)
	app.Get("/api/v1/products", deps.Product.ListProducts)
}
