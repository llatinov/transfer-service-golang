package tests

import (
	"fmt"
	"testing"
	"transfer-service-golang/internal/db"
	"transfer-service-golang/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DummyPublisher struct {
	Events []string
}

func (d *DummyPublisher) Publish(event string) error {
	d.Events = append(d.Events, event)
	return nil
}

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "postgres://postgres:password@localhost:5432/transferdb?sslmode=disable"
	dbConn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	if err := db.AutoMigrate(dbConn); err != nil {
		t.Fatalf("migration failed: %v", err)
	}
	return dbConn
}

func TestTransferFunds_Success(t *testing.T) {
	dbConn := setupTestDB(t)
	publisher := &DummyPublisher{}
	svc := &service.TransferService{DB: dbConn, Publisher: publisher}

	from := db.Account{Owner: "Alice", Balance: 1000}
	to := db.Account{Owner: "Bob", Balance: 500}
	dbConn.Create(&from)
	dbConn.Create(&to)

	err := svc.TransferFunds(service.TransferRequest{
		FromAccountID: from.ID,
		ToAccountID:   to.ID,
		Amount:        300,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updatedFrom, updatedTo db.Account
	dbConn.First(&updatedFrom, from.ID)
	dbConn.First(&updatedTo, to.ID)

	if updatedFrom.Balance != 700 || updatedTo.Balance != 800 {
		t.Fatalf("unexpected balances: from=%d to=%d", updatedFrom.Balance, updatedTo.Balance)
	}

	if len(publisher.Events) != 1 {
		t.Fatalf("expected 1 publish call, got %d", len(publisher.Events))
	}

	expected := fmt.Sprintf("TransferCreated: %d -> %d : %d", from.ID, to.ID, 300)
	if publisher.Events[0] != expected {
		t.Fatalf("unexpected event: got %q, want %q", publisher.Events[0], expected)
	}
}
