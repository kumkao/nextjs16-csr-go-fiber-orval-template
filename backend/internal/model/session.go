package model

import (
	"time"

	"gorm.io/gorm"
)

type Session struct {
	ID          uint           `gorm:"primaryKey;column:id"`
	UserID      uint           `gorm:"column:user_id;not null;index"`
	TokenHash   string         `gorm:"column:token_hash;not null;uniqueIndex"`
	Provider    string         `gorm:"column:provider;not null;default:'password'"`
	ExpiresAt   time.Time      `gorm:"column:expires_at;not null"`
	RevokedAt   *time.Time     `gorm:"column:revoked_at"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
	LastUpdated time.Time      `gorm:"column:last_updated;autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (Session) TableName() string {
	return "SESSIONS"
}
