package pix

import (
	"context"
	"errors"
)

type AccountRepository interface {
	FindByPixKey(ctx context.Context, pixKey string) (*Account, error)
	UpdateBalanceInTransaction(ctx context.Context, from *Account, to *Account, amount int64) error
}

type PixService struct {
	repo AccountRepository
}

func NewPixService(repo AccountRepository) *PixService {
	return &PixService{repo: repo}
}

func (s *PixService) Transfer(ctx context.Context, fromKey, toKey string, amount int64) error {
	if fromKey == toKey {
		return errors.New("Não é possível fazer um PIX para a mesma conta")
	}

	accountFrom, err := s.repo.FindByPixKey(ctx, fromKey)
	if err != nil {
		return errors.New("Conta de origem não encontrada")
	}

	accountTo, err := s.repo.FindByPixKey(ctx, toKey)
	if err != nil {
		return errors.New("Conta de destino não encontrada")
	}

	if err := accountFrom.Debit(amount); err != nil {
		return err
	}

	accountTo.Credit(amount)

	err = s.repo.UpdateBalanceInTransaction(ctx, accountFrom, accountTo, amount)
	if err != nil {
		return errors.New("Falha crítca ao processar transação financeira.")
	}

	return nil

}
