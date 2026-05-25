package pix

import (
	"errors"
	"sync"
	"time"
)

type Account struct {
	mu        sync.Mutex
	ID        string
	PixKey    string
	Balance   int64
	CreatedAt time.Time
}

func (a *Account) Debit(amount int64) error {
	a.mu.Lock()         // Tranca a porta: Nenhuma outra Goroutine mexe nessa conta agora
	defer a.mu.Unlock() // Destranca a porta automaticamente quando a função terminar (mesmo se der erro)

	if amount <= 0 {
		return errors.New("o valor da transferencia deve ser maior que zero")
	}
	if a.Balance < amount {
		return errors.New("saldo insuficiente para realizar o PIX")
	}

	a.Balance -= amount
	return nil
}

// Credit também precisa da trava, para não sofrer interferência enquanto soma o dinheiro
func (a *Account) Credit(amount int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Balance += amount
}
