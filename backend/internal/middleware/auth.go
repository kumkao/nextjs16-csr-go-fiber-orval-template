package middleware

import (
	"strings"

	"wms/internal/auth"
	"wms/internal/config"
	"wms/pkg/response"

	"github.com/gofiber/fiber/v2"
	jwt "github.com/golang-jwt/jwt/v5"
)

func RequireAuth(cfg config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		headers := c.Get("Authorization")
		if !strings.HasPrefix(headers, "Bearer ") {
			return response.Unauthorized(c, "missing token")
		}

		token, err := auth.VerifyAccessToken(cfg, strings.TrimPrefix(headers, "Bearer "))
		if err != nil || !token.Valid {
			return response.Unauthorized(c, "invalid or expired token")
		}

		claims, ok := token.Claims.(*auth.Claims)
		if !ok {
			return response.Unauthorized(c, "invalid token claims")
		}

		c.Locals("userID", claims.UserID)
		c.Locals("userRole", claims.Role)
		return c.Next()
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("userRole").(string)
		for _, candidate := range roles {
			if candidate == role {
				return c.Next()
			}
		}
		return response.Forbidden(c, "insufficient permissions")
	}
}

func AuthFromToken(token *jwt.Token) (*auth.Claims, bool) {
	claims, ok := token.Claims.(*auth.Claims)
	return claims, ok
}
