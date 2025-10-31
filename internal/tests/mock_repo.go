package tests

import (
	"errors"
	"transfer-service-golang/internal/db"
	"transfer-service-golang/internal/service"
)

type MockRepo struct {
	Accounts    map[uint]db.Account
	Transfers   []db.Transfer
	TxFunc      func(service.AccountRepository) error
	GetCalls    int
	UpdateCalls int
	CreateCalls int
}

func (m *MockRepo) GetAccount(id uint) (db.Account, error) {
	m.GetCalls++
	acc, ok := m.Accounts[id]
	if !ok {
		return db.Account{}, errors.New("not found")
	}
	return acc, nil
}

func (m *MockRepo) UpdateAccount(a *db.Account) error {
	m.UpdateCalls++
	m.Accounts[a.ID] = *a
	return nil
}

func (m *MockRepo) CreateTransfer(t *db.Transfer) error {
	m.CreateCalls++
	m.Transfers = append(m.Transfers, *t)
	return nil
}

func (m *MockRepo) GetOutgoingTransfers(fromAccountID uint) ([]db.Transfer, error) {
	var result []db.Transfer
	for _, t := range m.Transfers {
		if t.FromAccountID == fromAccountID {
			result = append(result, t)
		}
	}
	return result, nil
}

func (m *MockRepo) RunInTransaction(fn func(service.AccountRepository) error) error {
	m.TxFunc = fn
	return fn(m)
}
