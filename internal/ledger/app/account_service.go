package app

import (
	"FinFlow/internal/ledger/domain"
	"context"
	"errors"
	"time"
)

type OpenUserAccountCommand struct {
	UserID   string
	Currency string
	At       time.Time
}

type OpenSystemAccountCommand struct {
	Currency string
	At       time.Time
}

type AccountStatusCommand struct {
	AccountID domain.AccountID
	At        time.Time
}

func (s *LedgerService) OpenUserAccount(ctx context.Context, cmd OpenUserAccountCommand) (*domain.Account, []domain.DomainEvent, error) {

	currency, err := domain.NewCurrency(cmd.Currency)
	if err != nil {
		return nil, nil, err
	}

	acc, err := domain.OpenUserAccount(s.ids.NewAccountID(), domain.UserID(cmd.UserID), currency, cmd.At)
	if err != nil {
		return nil, nil, err
	}

	return s.saveNewAccount(ctx, acc)
}

func (s *LedgerService) OpenSystemAccount(ctx context.Context, cmd OpenSystemAccountCommand) (*domain.Account, []domain.DomainEvent, error) {

	currency, err := domain.NewCurrency(cmd.Currency)
	if err != nil {
		return nil, nil, err
	}

	acc, err := domain.OpenSystemAccount(s.ids.NewAccountID(), currency, cmd.At)
	if err != nil {
		return nil, nil, err
	}

	var events []domain.DomainEvent

	err = s.uow.Do(ctx, func(r Repositories) error {
		existing, err := r.Accounts.FindSystemAccount(ctx, currency)
		if err != nil && !errors.Is(err, domain.ErrSystemAccountNotFound) {
			return err
		}
		if existing != nil {
			return domain.ErrSystemAccountExists
		}

		if err := r.Accounts.Save(ctx, acc); err != nil {
			return err
		}
		events = acc.PullEvents()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return acc, events, nil
}

func (s *LedgerService) Freeze(ctx context.Context, cmd AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error) {
	return s.mutateAccount(ctx, cmd.AccountID, func(a *domain.Account) error {
		return a.Freeze(cmd.At)
	})
}

func (s *LedgerService) Unfreeze(ctx context.Context, cmd AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error) {
	return s.mutateAccount(ctx, cmd.AccountID, func(a *domain.Account) error {
		return a.Unfreeze(cmd.At)
	})
}

func (s *LedgerService) Close(ctx context.Context, cmd AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error) {
	return s.mutateAccount(ctx, cmd.AccountID, func(a *domain.Account) error {
		return a.Close(cmd.At)
	})
}

func (s *LedgerService) GetAccount(ctx context.Context, id domain.AccountID) (*domain.Account, error) {

	var result *domain.Account

	err := s.uow.Do(ctx, func(r Repositories) error {
		acc, err := r.Accounts.FindByID(ctx, id)
		if err != nil {
			return err
		}
		result = acc
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *LedgerService) GetTransaction(ctx context.Context, id domain.TransactionID) (*domain.Transaction, error) {

	var result *domain.Transaction

	err := s.uow.Do(ctx, func(r Repositories) error {
		tx, err := r.Transactions.FindByID(ctx, id)
		if err != nil {
			return err
		}
		result = tx
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *LedgerService) saveNewAccount(ctx context.Context, acc *domain.Account) (*domain.Account, []domain.DomainEvent, error) {

	var events []domain.DomainEvent

	err := s.uow.Do(ctx, func(r Repositories) error {
		if err := r.Accounts.Save(ctx, acc); err != nil {
			return err
		}
		events = acc.PullEvents()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return acc, events, nil
}

func (s *LedgerService) mutateAccount(ctx context.Context, id domain.AccountID, apply func(*domain.Account) error) (*domain.Account, []domain.DomainEvent, error) {

	var result *domain.Account
	var events []domain.DomainEvent

	err := s.uow.Do(ctx, func(r Repositories) error {
		acc, err := r.Accounts.FindByID(ctx, id)
		if err != nil {
			return err
		}

		if err := apply(acc); err != nil {
			return err
		}

		if err := r.Accounts.Save(ctx, acc); err != nil {
			return err
		}

		result = acc
		events = acc.PullEvents()
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return result, events, nil
}
