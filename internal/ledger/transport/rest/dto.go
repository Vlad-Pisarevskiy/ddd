package rest

import (
	"FinFlow/internal/ledger/domain"
	"time"
)

type openUserAccountRequest struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
}

type openSystemAccountRequest struct {
	Currency string `json:"currency"`
}

type transferRequest struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Amount      int64  `json:"amount"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

type depositRequest struct {
	To          string `json:"to"`
	Amount      int64  `json:"amount"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

type withdrawRequest struct {
	From        string `json:"from"`
	Amount      int64  `json:"amount"`
	Key         string `json:"key"`
	Description string `json:"description"`
}

type accountResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id,omitempty"`
	Currency  string    `json:"currency"`
	Balance   int64     `json:"balance"`
	Status    string    `json:"status"`
	Type      string    `json:"type"`
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

type postingResponse struct {
	AccountID string `json:"account_id"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
}

type transactionResponse struct {
	ID          string            `json:"id"`
	Key         string            `json:"key,omitempty"`
	Description string            `json:"description"`
	CreatedAt   time.Time         `json:"created_at"`
	Postings    []postingResponse `json:"postings"`
}

func toAccountResponse(a *domain.Account) accountResponse {
	return accountResponse{
		ID:        string(a.ID()),
		UserID:    string(a.UserID()),
		Currency:  a.Currency().Code(),
		Balance:   a.Balance().Amount(),
		Status:    string(a.Status()),
		Type:      string(a.Type()),
		Version:   a.Version(),
		CreatedAt: a.Created(),
	}
}

func toTransactionResponse(t *domain.Transaction) transactionResponse {
	postings := make([]postingResponse, 0, len(t.Postings()))
	for _, p := range t.Postings() {
		postings = append(postings, postingResponse{
			AccountID: string(p.AccountID()),
			Amount:    p.Money().Amount(),
			Currency:  p.Money().Currency().Code(),
		})
	}

	return transactionResponse{
		ID:          string(t.ID()),
		Key:         string(t.Key()),
		Description: t.Description(),
		CreatedAt:   t.CreatedAt(),
		Postings:    postings,
	}
}
