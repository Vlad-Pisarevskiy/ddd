package memory

import (
	"FinFlow/internal/ledger/app"
	"context"
	"sync"
)

type UnitOfWork struct {
	mu       sync.Mutex
	accounts *AccountRepository
	txns     *TransactionRepository
}

var _ app.UnitOfWork = (*UnitOfWork)(nil)

func NewUnitOfWork(accounts *AccountRepository, txns *TransactionRepository) *UnitOfWork {
	return &UnitOfWork{
		accounts: accounts,
		txns:     txns,
	}
}

func (u *UnitOfWork) Do(ctx context.Context, fn func(r app.Repositories) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	accSnap := u.accounts.snapshot()
	txSnap := u.txns.snapshot()

	repos := app.Repositories{
		Accounts:     u.accounts,
		Transactions: u.txns,
	}

	if err := fn(repos); err != nil {
		u.accounts.restore(accSnap)
		u.txns.restore(txSnap)
		return err
	}

	return nil
}
