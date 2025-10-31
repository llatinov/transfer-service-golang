package service

import (
	"errors"
	"fmt"
	"transfer-service-golang/internal/db"
)

type TransferService struct {
	Repo      AccountRepository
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

	return s.Repo.RunInTransaction(func(repo AccountRepository) error {
		from, err := repo.GetAccount(req.FromAccountID)
		if err != nil {
			return err
		}
		to, err := repo.GetAccount(req.ToAccountID)
		if err != nil {
			return err
		}

		if from.Balance < req.Amount {
			return ErrInsufficientFunds
		}

		from.Balance -= req.Amount
		to.Balance += req.Amount

		if err := repo.UpdateAccount(&from); err != nil {
			return err
		}
		if err := repo.UpdateAccount(&to); err != nil {
			return err
		}

		t := &db.Transfer{FromAccountID: req.FromAccountID, ToAccountID: req.ToAccountID, Amount: req.Amount}
		if err := repo.CreateTransfer(t); err != nil {
			return err
		}

		// Publish transfer event (mocked)
		event := fmt.Sprintf("TransferCreated: %d -> %d : %d", req.FromAccountID, req.ToAccountID, req.Amount)
		return s.Publisher.Publish(event)
	})
}

func (s *TransferService) GetOutgoingTransfers(fromAccountID uint) ([]db.Transfer, error) {
	return s.Repo.GetOutgoingTransfers(fromAccountID)
}
