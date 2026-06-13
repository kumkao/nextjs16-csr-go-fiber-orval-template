package auth

import "errors"

type Identity struct {
	ProviderName string
	ExternalID   string
	Username     string
	Email        string
	DisplayName  string
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountDisabled    = errors.New("account is disabled")
)
