package tests

import (
	"testing"
	"transfer-service-golang/internal/db"
	"transfer-service-golang/internal/service"
)

func TestTransferFunds_Success(t *testing.T) {
	mock_repo := &MockRepo{
		Accounts: map[uint]db.Account{
			1: {ID: 1, Owner: "Alice", Balance: 1000},
			2: {ID: 2, Owner: "Bob", Balance: 500},
		},
	}

	mock_publisher := &MockPublisher{}
	svc := &service.TransferService{Repo: mock_repo, Publisher: mock_publisher}

	err := svc.TransferFunds(service.TransferRequest{
		FromAccountID: 1,
		ToAccountID:   2,
		Amount:        300,
	})

	if err != nil {
		t.Fatalf("unexpected error while transferring funds: %v", err)
	}

	// Assert balances updated
	if mock_repo.Accounts[1].Balance != 700 || mock_repo.Accounts[2].Balance != 800 {
		t.Fatalf("unexpected balances: %+v", mock_repo.Accounts)
	}

	// Assert repository calls
	if mock_repo.GetCalls != 2 {
		t.Fatalf("expected at least 2 GetAccount calls")
	}
	if mock_repo.CreateCalls != 1 {
		t.Fatalf("expected 1 CreateTransfer call, got %d", mock_repo.CreateCalls)
	}

	// Assert event published
	if len(mock_publisher.Events) != 1 {
		t.Fatalf("expected 1 publish call, got %d", len(mock_publisher.Events))
	}

	// Get transfers
	transfers, _ := svc.GetOutgoingTransfers(1)
	if len(transfers) != 1 {
		t.Fatalf("expected 1 Transfer transaction for Account 1, got: %v", len(transfers))
	}
	if err != nil {
		t.Fatalf("unexpected error while getting transfers: %v", err)
	}
}
