package idgen

import (
	"FinFlow/internal/ledger/domain"

	"github.com/google/uuid"
)

type UUIDGenerator struct{}

var _ domain.IDGenerator = (*UUIDGenerator)(nil)

func (UUIDGenerator) Generate() domain.TransactionID {
	return domain.TransactionID(uuid.NewString())
}

func (UUIDGenerator) NewAccountID() domain.AccountID {
	return domain.AccountID(uuid.NewString())
}
