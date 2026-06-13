package model

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID          uint           `gorm:"primaryKey;column:id"`
	Name        string         `gorm:"column:name;not null"`
	SKU         string         `gorm:"column:sku;not null;uniqueIndex"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
	LastUpdated time.Time      `gorm:"column:last_updated;autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (Product) TableName() string {
	return "PRODUCTS"
}
