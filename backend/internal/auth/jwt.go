package auth

import (
	"time"

	"wms/internal/config"

	jwt "github.com/golang-jwt/jwt/v5"
)

func VerifyAccessToken(cfg config.Config, tokenString string) (*jwt.Token, error) {
	return jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		return []byte(cfg.JWT.Secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithLeeway(10*time.Second))
}
