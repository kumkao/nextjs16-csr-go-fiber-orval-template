package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"wms/internal/dto"
	"wms/internal/model"
)

var ErrNotFound = errors.New("not found")

type UserRepository interface {
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	UpdatePasswordHash(ctx context.Context, id uint, passwordHash string) error
	List(ctx context.Context) ([]model.User, error)
}

type SessionRepository interface {
	Create(ctx context.Context, session *model.Session) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*model.Session, error)
	Revoke(ctx context.Context, tokenHash string) error
	RevokeAllForUser(ctx context.Context, userID uint) error
}

type ProductRepository interface {
	List(ctx context.Context, q dto.PaginationQuery) ([]model.Product, int64, error)
}

type MemoryUserRepository struct {
	mu     sync.RWMutex
	nextID uint
	users  map[uint]*model.User
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		nextID: 1,
		users:  make(map[uint]*model.User),
	}
}

func (r *MemoryUserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if strings.EqualFold(user.Username, username) {
			copyUser := *user
			return &copyUser, nil
		}
	}

	return nil, ErrNotFound
}

func (r *MemoryUserRepository) FindByID(ctx context.Context, id uint) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return nil, ErrNotFound
	}

	copyUser := *user
	return &copyUser, nil
}

func (r *MemoryUserRepository) Create(ctx context.Context, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user.ID = r.nextID
	r.nextID++
	copyUser := *user
	r.users[user.ID] = &copyUser
	return nil
}

func (r *MemoryUserRepository) UpdatePasswordHash(ctx context.Context, id uint, passwordHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.users[id]
	if !ok {
		return ErrNotFound
	}
	user.PasswordHash = passwordHash
	return nil
}

func (r *MemoryUserRepository) List(ctx context.Context) ([]model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]model.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, *user)
	}
	return users, nil
}

type MemorySessionRepository struct {
	mu       sync.RWMutex
	sessions map[string]*model.Session
}

func NewMemorySessionRepository() *MemorySessionRepository {
	return &MemorySessionRepository{
		sessions: make(map[string]*model.Session),
	}
}

func (r *MemorySessionRepository) Create(ctx context.Context, session *model.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copySession := *session
	r.sessions[session.TokenHash] = &copySession
	return nil
}

func (r *MemorySessionRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*model.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	session, ok := r.sessions[tokenHash]
	if !ok {
		return nil, ErrNotFound
	}

	copySession := *session
	return &copySession, nil
}

func (r *MemorySessionRepository) Revoke(ctx context.Context, tokenHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	session, ok := r.sessions[tokenHash]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC()
	session.RevokedAt = &now
	return nil
}

func (r *MemorySessionRepository) RevokeAllForUser(ctx context.Context, userID uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	for _, session := range r.sessions {
		if session.UserID == userID {
			session.RevokedAt = &now
		}
	}
	return nil
}

type MemoryProductRepository struct {
	products []model.Product
}

func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: []model.Product{
			{ID: 1, Name: "Box", SKU: "BOX-001", CreatedAt: time.Now().UTC().Add(-48 * time.Hour)},
			{ID: 2, Name: "Pallet", SKU: "PAL-002", CreatedAt: time.Now().UTC().Add(-24 * time.Hour)},
			{ID: 3, Name: "Label Roll", SKU: "LBL-003", CreatedAt: time.Now().UTC()},
		},
	}
}

func (r *MemoryProductRepository) List(ctx context.Context, q dto.PaginationQuery) ([]model.Product, int64, error) {
	filtered := make([]model.Product, 0, len(r.products))
	search := strings.ToLower(strings.TrimSpace(q.Search))
	for _, product := range r.products {
		if search == "" || strings.Contains(strings.ToLower(product.Name), search) || strings.Contains(strings.ToLower(product.SKU), search) {
			filtered = append(filtered, product)
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
	})

	total := int64(len(filtered))
	start := (q.Page - 1) * q.Limit
	if start > len(filtered) {
		return []model.Product{}, total, nil
	}
	end := start + q.Limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end], total, nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
