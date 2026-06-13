package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"wms/internal/dto"
	"wms/internal/model"

	"go.opentelemetry.io/otel"
	"gorm.io/gorm"
)

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "users.find_by_username")
	defer span.End()

	var user model.User
	err := r.db.WithContext(ctx).
		Where("LOWER(username) = LOWER(?)", strings.TrimSpace(username)).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) FindByID(ctx context.Context, id uint) (*model.User, error) {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "users.find_by_id")
	defer span.End()

	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) Create(ctx context.Context, user *model.User) error {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "users.create")
	defer span.End()

	return r.db.WithContext(ctx).Create(user).Error
}

func (r *GormUserRepository) UpdatePasswordHash(ctx context.Context, id uint, passwordHash string) error {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "users.update_password_hash")
	defer span.End()

	result := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Updates(map[string]any{"password_hash": passwordHash})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormUserRepository) List(ctx context.Context) ([]model.User, error) {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "users.list")
	defer span.End()

	var users []model.User
	if err := r.db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

type GormSessionRepository struct {
	db *gorm.DB
}

func NewGormSessionRepository(db *gorm.DB) *GormSessionRepository {
	return &GormSessionRepository{db: db}
}

func (r *GormSessionRepository) Create(ctx context.Context, session *model.Session) error {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "sessions.create")
	defer span.End()

	return r.db.WithContext(ctx).Create(session).Error
}

func (r *GormSessionRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*model.Session, error) {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "sessions.find_by_token_hash")
	defer span.End()

	var session model.Session
	err := r.db.WithContext(ctx).
		Where("token_hash = ?", tokenHash).
		First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *GormSessionRepository) Revoke(ctx context.Context, tokenHash string) error {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "sessions.revoke")
	defer span.End()

	result := r.db.WithContext(ctx).
		Model(&model.Session{}).
		Where("token_hash = ?", tokenHash).
		Updates(map[string]any{"revoked_at": gorm.Expr("NOW()")})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GormSessionRepository) RevokeAllForUser(ctx context.Context, userID uint) error {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "sessions.revoke_all_for_user")
	defer span.End()

	result := r.db.WithContext(ctx).
		Model(&model.Session{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now().UTC())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

type GormProductRepository struct {
	db *gorm.DB
}

func NewGormProductRepository(db *gorm.DB) *GormProductRepository {
	return &GormProductRepository{db: db}
}

func (r *GormProductRepository) List(ctx context.Context, q dto.PaginationQuery) ([]model.Product, int64, error) {
	ctx, span := otel.Tracer("wms.repository").Start(ctx, "products.list")
	defer span.End()

	query := r.db.WithContext(ctx).Model(&model.Product{})
	search := strings.TrimSpace(q.Search)
	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(sku) LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []model.Product
	offset := (q.Page - 1) * q.Limit
	if err := query.
		Order("created_at DESC").
		Offset(offset).
		Limit(q.Limit).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
