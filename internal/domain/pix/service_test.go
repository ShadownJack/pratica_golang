package pix

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type MockAccountRepo struct {
	accounts map[string]*Account
}

func (m *MockAccountRepo) FindByPixKey(ctx context.Context, pixKey string) (*Account, error) {
	account, exists := m.accounts[pixKey]
	if !exists {
		return nil, errors.New("Conta não encontrada")
	}
	return account, nil
}

func (m *MockAccountRepo) UpdateBalanceInTransaction(ctx context.Context, from *Account, to *Account, amount int64) error {
	time.Sleep(2 * time.Millisecond)
	return nil
}

func TestPixService_Transfer_RaceCondition(t *testing.T) {
	mockRepo := &MockAccountRepo{
		accounts: map[string]*Account{
			"david@gmail.com":  {PixKey: "david@gmail.com", Balance: 5000},
			"aleatory@xss.com": {PixKey: "aleatory@xss.com", Balance: 0},
		},
	}

	service := NewPixService(mockRepo)

	var wg sync.WaitGroup
	requisicoesSimultaneas := 100

	for i := 0; i < requisicoesSimultaneas; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			_ = service.Transfer(context.Background(), "david@gmail.com", "aleatory@xss.com", 100)
		}()
	}

	wg.Wait()

	contaDavid, _ := mockRepo.FindByPixKey(context.Background(), "david@gmail.com")
	contaAleatory, _ := mockRepo.FindByPixKey(context.Background(), "aleatory@xss.com")

	if contaDavid.Balance < 0 {
		t.Errorf("FALHA DE SEGURANÇA CRÍTICA: o saldo ficou negativo! Saldo final: %d centavo", contaDavid.Balance)
	}
	t.Logf("Auditoria - Saldo David: %d | Saldo Aleatory: %d", contaDavid.Balance, contaAleatory.Balance)
}
