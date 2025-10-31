package db

import (
	"time"

	"gorm.io/gorm"
)

type Account struct {
	ID        uint   `gorm:"primaryKey"`
	Owner     string `gorm:"not null"`
	Balance   int64  `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Transfer struct {
	ID            uint  `gorm:"primaryKey"`
	FromAccountID uint  `gorm:"not null"`
	ToAccountID   uint  `gorm:"not null"`
	Amount        int64 `gorm:"not null"`
	CreatedAt     time.Time
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&Account{}, &Transfer{})
}
