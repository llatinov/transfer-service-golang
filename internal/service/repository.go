package service

import "transfer-service-golang/internal/db"

type AccountRepository interface {
	GetAccount(id uint) (db.Account, error)
	UpdateAccount(account *db.Account) error
	CreateTransfer(t *db.Transfer) error
	GetOutgoingTransfers(fromAccountID uint) ([]db.Transfer, error)
	RunInTransaction(fn func(AccountRepository) error) error
}
