package middleware

import (
	"wms/internal/config"

	"github.com/gofiber/fiber/v2/middleware/cors"
)

func CORS(cfg config.Config) cors.Config {
	return cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Authorization",
		AllowCredentials: true,
	}
}
