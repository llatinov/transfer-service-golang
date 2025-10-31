package service

import (
	"errors"
	"fmt"
	"transfer-service-golang/internal/db"

	"gorm.io/gorm"
)

type TransferService struct {
	DB        *gorm.DB
	Publisher EventPublisher
}

type TransferRequest struct {
	FromAccountID uint  `json:"from_account_id"`
	ToAccountID   uint  `json:"to_account_id"`
	Amount        int64 `json:"amount"`
}

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidTransfer   = errors.New("invalid transfer")
)

func (s *TransferService) TransferFunds(req TransferRequest) error {
	if req.FromAccountID == req.ToAccountID || req.Amount <= 0 {
		return ErrInvalidTransfer
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		var from, to db.Account
		if err := tx.First(&from, req.FromAccountID).Error; err != nil {
			return err
		}
		if err := tx.First(&to, req.ToAccountID).Error; err != nil {
			return err
		}

		if from.Balance < req.Amount {
			return ErrInsufficientFunds
		}

		from.Balance -= req.Amount
		to.Balance += req.Amount

		if err := tx.Save(&from).Error; err != nil {
			return err
		}
		if err := tx.Save(&to).Error; err != nil {
			return err
		}

		transfer := db.Transfer{
			FromAccountID: req.FromAccountID,
			ToAccountID:   req.ToAccountID,
			Amount:        req.Amount,
		}
		if err := tx.Create(&transfer).Error; err != nil {
			return err
		}

		// Publish transfer event (mocked)
		event := fmt.Sprintf("TransferCreated: %d -> %d : %d", req.FromAccountID, req.ToAccountID, req.Amount)
		return s.Publisher.Publish(event)
	})
}
