package service

import (
	"transfer-service-golang/internal/db"

	"gorm.io/gorm"
)

type GormAccountRepository struct {
	db *gorm.DB
}

func NewGormAccountRepository(dbConn *gorm.DB) *GormAccountRepository {
	return &GormAccountRepository{db: dbConn}
}

func (r *GormAccountRepository) GetAccount(id uint) (db.Account, error) {
	var account db.Account
	err := r.db.First(&account, id).Error
	return account, err
}

func (r *GormAccountRepository) UpdateAccount(account *db.Account) error {
	return r.db.Save(account).Error
}

func (r *GormAccountRepository) CreateTransfer(t *db.Transfer) error {
	return r.db.Create(t).Error
}

func (r *GormAccountRepository) GetOutgoingTransfers(fromAccountID uint) ([]db.Transfer, error) {
	var transfers []db.Transfer
	err := r.db.
		Where("from_account_id = ?", fromAccountID).
		Order("created_at DESC").
		Find(&transfers).Error
	return transfers, err
}

func (r *GormAccountRepository) RunInTransaction(fn func(AccountRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &GormAccountRepository{db: tx}
		return fn(txRepo)
	})
}
