package providers

import (
	"context"

	"wms/internal/auth"
	"wms/internal/model"
	"wms/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type PasswordCredentials struct {
	Username string
	Password string
}

type PasswordProvider struct {
	Users repository.UserRepository
}

func (p PasswordProvider) ProviderName() string {
	return "password"
}

func (p PasswordProvider) Authenticate(ctx context.Context, credentials any) (*auth.Identity, error) {
	creds, ok := credentials.(PasswordCredentials)
	if !ok {
		return nil, auth.ErrInvalidCredentials
	}

	user, err := p.Users.FindByUsername(ctx, creds.Username)
	if err != nil {
		return nil, auth.ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, auth.ErrAccountDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password)); err != nil {
		return nil, auth.ErrInvalidCredentials
	}

	return &auth.Identity{
		ProviderName: "password",
		Username:     user.Username,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
	}, nil
}

func NewPasswordUser(username, email, password, displayName string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		Role:         "staff",
		IsActive:     true,
	}, nil
}
