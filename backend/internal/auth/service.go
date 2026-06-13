package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"wms/internal/config"
	"wms/internal/dto"
	"wms/internal/model"
	"wms/internal/repository"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/markbates/goth"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID uint   `json:"sub"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type Service struct {
	cfg      config.Config
	users    repository.UserRepository
	sessions repository.SessionRepository
}

func NewService(cfg config.Config, users repository.UserRepository, sessions repository.SessionRepository) *Service {
	return &Service{cfg: cfg, users: users, sessions: sessions}
}

func (s *Service) Register(ctx context.Context, user *model.User) (*dto.TokenResponse, error) {
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return s.issueSession(ctx, user, "password")
}

func (s *Service) LoginPassword(ctx context.Context, username, password string) (*dto.TokenResponse, *dto.UserResponse, error) {
	user, err := s.users.FindByUsername(ctx, username)
	if err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, nil, ErrAccountDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	tokens, err := s.issueSession(ctx, user, "password")
	if err != nil {
		return nil, nil, err
	}

	return tokens, &dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
	}, nil
}

func (s *Service) LoginOAuth(ctx context.Context, gothUser goth.User, providerName string) (*dto.TokenResponse, *dto.UserResponse, error) {
	user, err := s.findOrCreateOAuthUser(ctx, gothUser, providerName)
	if err != nil {
		return nil, nil, err
	}

	tokens, err := s.issueSession(ctx, user, providerName)
	if err != nil {
		return nil, nil, err
	}

	return tokens, &dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
	}, nil
}

func (s *Service) findOrCreateOAuthUser(ctx context.Context, gothUser goth.User, providerName string) (*model.User, error) {
	username := oauthUsername(gothUser, providerName)
	user, err := s.users.FindByUsername(ctx, username)
	if err == nil {
		if !user.IsActive {
			return nil, ErrAccountDisabled
		}
		return user, nil
	}
	if err != repository.ErrNotFound {
		return nil, err
	}

	displayName := strings.TrimSpace(gothUser.Name)
	if displayName == "" {
		displayName = strings.TrimSpace(gothUser.NickName)
	}
	if displayName == "" {
		displayName = username
	}

	user = &model.User{
		Username:    username,
		Email:       gothUser.Email,
		DisplayName: displayName,
		Role:        "staff",
		IsActive:    true,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func oauthUsername(gothUser goth.User, providerName string) string {
	if email := strings.TrimSpace(strings.ToLower(gothUser.Email)); email != "" {
		return email
	}
	if nickName := strings.TrimSpace(strings.ToLower(gothUser.NickName)); nickName != "" {
		return nickName
	}
	if name := strings.TrimSpace(strings.ToLower(gothUser.Name)); name != "" {
		return strings.ReplaceAll(name, " ", ".")
	}
	if userID := strings.TrimSpace(gothUser.UserID); userID != "" {
		return fmt.Sprintf("%s:%s", providerName, userID)
	}
	return fmt.Sprintf("%s:user", providerName)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*dto.TokenResponse, error) {
	tokenHash := hashToken(refreshToken)
	session, err := s.sessions.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if session.RevokedAt != nil || time.Now().UTC().After(session.ExpiresAt) {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.FindByID(ctx, session.UserID)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	_ = s.sessions.Revoke(ctx, tokenHash)
	return s.issueSession(ctx, user, session.Provider)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.sessions.Revoke(ctx, hashToken(refreshToken))
}

func (s *Service) issueSession(ctx context.Context, user *model.User, provider string) (*dto.TokenResponse, error) {
	rawRefreshToken, tokenHash, err := generateRefreshToken()
	if err != nil {
		return nil, err
	}

	session := &model.Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		Provider:  provider,
		ExpiresAt: time.Now().UTC().Add(s.cfg.JWT.RefreshExpiry),
	}
	if err := s.sessions.Create(ctx, session); err != nil {
		return nil, err
	}

	accessToken, err := s.signAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
		ExpiresIn:    int(s.cfg.JWT.AccessExpiry.Seconds()),
	}, nil
}

func (s *Service) signAccessToken(user *model.User) (string, error) {
	claims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(int(user.ID)),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(s.cfg.JWT.AccessExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			Issuer:    "wms",
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWT.Secret))
}

func generateRefreshToken() (string, string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(buffer)
	return raw, hashToken(raw), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", sum)
}
