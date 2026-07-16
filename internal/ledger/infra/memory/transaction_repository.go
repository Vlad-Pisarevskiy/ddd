package memory

import (
	"FinFlow/internal/ledger/domain"
	"context"
	"sync"
)

type TransactionRepository struct {
	byID  map[domain.TransactionID]*domain.Transaction
	byKey map[domain.IdempotencyKey]*domain.Transaction
	mu    sync.RWMutex
}

var _ domain.TransactionRepository = (*TransactionRepository)(nil)

func NewTransactionRepository() *TransactionRepository {

	var repo TransactionRepository

	repo.byID = make(map[domain.TransactionID]*domain.Transaction)
	repo.byKey = make(map[domain.IdempotencyKey]*domain.Transaction)

	return &repo
}

func (t *TransactionRepository) Save(ctx context.Context, tx *domain.Transaction) error {

	t.mu.Lock()
	defer t.mu.Unlock()

	t.byID[tx.ID()] = tx
	if tx.Key() != "" {
		t.byKey[tx.Key()] = tx
	}

	return nil
}

func (t *TransactionRepository) FindByID(ctx context.Context, id domain.TransactionID) (*domain.Transaction, error) {

	t.mu.RLock()
	defer t.mu.RUnlock()

	tx, ok := t.byID[id]
	if !ok {
		return nil, domain.ErrTransactionNotFound
	}

	return tx, nil
}

func (t *TransactionRepository) FindByIdempotencyKey(ctx context.Context, key domain.IdempotencyKey) (*domain.Transaction, error) {

	t.mu.RLock()
	defer t.mu.RUnlock()

	tx, ok := t.byKey[key]
	if !ok {
		return nil, domain.ErrTransactionNotFound
	}

	return tx, nil
}

type txnSnapshot struct {
	byID  map[domain.TransactionID]*domain.Transaction
	byKey map[domain.IdempotencyKey]*domain.Transaction
}

func (t *TransactionRepository) snapshot() txnSnapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()

	byID := make(map[domain.TransactionID]*domain.Transaction, len(t.byID))
	for k, v := range t.byID {
		byID[k] = v
	}
	byKey := make(map[domain.IdempotencyKey]*domain.Transaction, len(t.byKey))
	for k, v := range t.byKey {
		byKey[k] = v
	}
	return txnSnapshot{byID: byID, byKey: byKey}
}

func (t *TransactionRepository) restore(snap txnSnapshot) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.byID = snap.byID
	t.byKey = snap.byKey
}
