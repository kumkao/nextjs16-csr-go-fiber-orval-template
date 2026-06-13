package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"wms/internal/auth"
	"wms/internal/auth/providers"
	"wms/internal/dto"
	"wms/internal/repository"
	"wms/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/markbates/goth/gothic"
)

type AuthHandler struct {
	svc      *auth.Service
	users    repository.UserRepository
	validate *validator.Validate
}

func NewAuthHandler(svc *auth.Service, users repository.UserRepository, validate *validator.Validate) *AuthHandler {
	return &AuthHandler{svc: svc, users: users, validate: validate}
}

// Register godoc
// @Summary Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register request"
// @Success 201 {object} dto.TokenResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid payload", nil)
	}
	if err := h.validate.Struct(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}

	user, err := providers.NewPasswordUser(req.Username, req.Email, req.Password, req.DisplayName)
	if err != nil {
		return response.InternalError(c, err)
	}

	tokens, err := h.svc.Register(c.Context(), user)
	if err != nil {
		return response.InternalError(c, err)
	}

	createdUser, _ := h.users.FindByUsername(c.Context(), req.Username)
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Created",
		"data": fiber.Map{
			"access_token":  tokens.AccessToken,
			"refresh_token": tokens.RefreshToken,
			"expires_in":    tokens.ExpiresIn,
			"user": fiber.Map{
				"id":           createdUser.ID,
				"username":     createdUser.Username,
				"email":        createdUser.Email,
				"display_name": createdUser.DisplayName,
				"role":         createdUser.Role,
			},
		},
	})
}

// Login godoc
// @Summary Login with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login request"
// @Success 200 {object} dto.TokenResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid payload", nil)
	}
	if err := h.validate.Struct(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}

	tokens, user, err := h.svc.LoginPassword(c.Context(), req.Username, req.Password)
	if err != nil {
		if err == auth.ErrInvalidCredentials || err == auth.ErrAccountDisabled {
			return response.Unauthorized(c, "invalid credentials")
		}
		return response.InternalError(c, err)
	}

	return response.Success(c, fiber.Map{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    tokens.ExpiresIn,
		"user":          user,
	})
}

// OAuthLogin godoc
// @Summary Start an OAuth login flow
// @Tags auth
// @Produce json
// @Param provider path string true "OAuth provider"
// @Router /auth/oauth/{provider} [get]
func (h *AuthHandler) OAuthLogin(c *fiber.Ctx) error {
	providerName := strings.TrimSpace(c.Params("provider"))
	if providerName == "" {
		return response.BadRequest(c, "provider is required", nil)
	}

	return adaptor.HTTPHandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		req = gothic.GetContextWithProvider(req, providerName)
		gothic.BeginAuthHandler(res, req)
	})(c)
}

// OAuthCallback godoc
// @Summary Complete an OAuth login flow
// @Tags auth
// @Produce json
// @Param provider path string true "OAuth provider"
// @Success 200 {object} dto.OAuthLoginResponse
// @Router /auth/oauth/{provider}/callback [get]
func (h *AuthHandler) OAuthCallback(c *fiber.Ctx) error {
	providerName := strings.TrimSpace(c.Params("provider"))
	if providerName == "" {
		return response.BadRequest(c, "provider is required", nil)
	}

	return adaptor.HTTPHandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		req = gothic.GetContextWithProvider(req, providerName)
		gothUser, err := gothic.CompleteUserAuth(res, req)
		if err != nil {
			writeOAuthError(res, http.StatusUnauthorized, err.Error())
			return
		}

		tokens, user, err := h.svc.LoginOAuth(req.Context(), gothUser, providerName)
		if err != nil {
			if err == auth.ErrInvalidCredentials || err == auth.ErrAccountDisabled {
				writeOAuthError(res, http.StatusUnauthorized, "invalid credentials")
				return
			}
			writeOAuthError(res, http.StatusInternalServerError, "failed to complete oauth login")
			return
		}

		writeOAuthSuccess(res, http.StatusOK, dto.OAuthLoginResponse{
			Success: true,
			Message: "OK",
			Data: dto.OAuthLoginData{
				AccessToken:  tokens.AccessToken,
				RefreshToken: tokens.RefreshToken,
				ExpiresIn:    tokens.ExpiresIn,
				User:         *user,
			},
		})
	})(c)
}

// Refresh godoc
// @Summary Refresh session tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshRequest true "Refresh request"
// @Success 200 {object} dto.TokenResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req dto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid payload", nil)
	}
	if err := h.validate.Struct(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}

	tokens, err := h.svc.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return response.Unauthorized(c, "invalid credentials")
	}

	return response.Success(c, tokens)
}

// Logout godoc
// @Summary Revoke a session
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshRequest true "Logout request"
// @Success 200 {object} map[string]string
// @Router /auth/logout [delete]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req dto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid payload", nil)
	}
	if err := h.validate.Struct(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}

	if err := h.svc.Logout(c.Context(), req.RefreshToken); err != nil {
		return response.InternalError(c, err)
	}

	return response.Success(c, fiber.Map{"message": "logged out"})
}

func writeOAuthSuccess(res http.ResponseWriter, status int, payload dto.OAuthLoginResponse) {
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(status)
	_ = json.NewEncoder(res).Encode(payload)
}

func writeOAuthError(res http.ResponseWriter, status int, message string) {
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(status)
	_ = json.NewEncoder(res).Encode(map[string]any{
		"success": false,
		"message": message,
	})
}
