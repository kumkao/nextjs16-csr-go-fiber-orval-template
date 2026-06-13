package auth

import (
	"fmt"
	"strings"

	"wms/internal/config"

	"github.com/gorilla/sessions"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	gothgithub "github.com/markbates/goth/providers/github"
	gothgoogle "github.com/markbates/goth/providers/google"
)

func ConfigureGoth(cfg config.Config) {
	store := sessions.NewCookieStore([]byte(cfg.SessionSecret))
	store.Options.Path = "/"
	store.Options.HttpOnly = true
	store.Options.Secure = false
	gothic.Store = store

	providers := make([]goth.Provider, 0, 2)
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		providers = append(providers, gothgoogle.New(cfg.GoogleClientID, cfg.GoogleClientSecret, oauthCallbackURL(cfg.AppURL, "google")))
	}
	if cfg.GithubClientID != "" && cfg.GithubClientSecret != "" {
		providers = append(providers, gothgithub.New(cfg.GithubClientID, cfg.GithubClientSecret, oauthCallbackURL(cfg.AppURL, "github")))
	}
	if len(providers) > 0 {
		goth.UseProviders(providers...)
	}
}

func oauthCallbackURL(baseURL, provider string) string {
	return fmt.Sprintf("%s/api/v1/auth/oauth/%s/callback", strings.TrimRight(baseURL, "/"), provider)
}
