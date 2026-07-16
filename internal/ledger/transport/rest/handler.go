package rest

import (
	"FinFlow/internal/ledger/app"
	"FinFlow/internal/ledger/domain"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Ledger interface {
	OpenUserAccount(ctx context.Context, cmd app.OpenUserAccountCommand) (*domain.Account, []domain.DomainEvent, error)
	OpenSystemAccount(ctx context.Context, cmd app.OpenSystemAccountCommand) (*domain.Account, []domain.DomainEvent, error)
	Freeze(ctx context.Context, cmd app.AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error)
	Unfreeze(ctx context.Context, cmd app.AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error)
	Close(ctx context.Context, cmd app.AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error)
	GetAccount(ctx context.Context, id domain.AccountID) (*domain.Account, error)
	GetTransaction(ctx context.Context, id domain.TransactionID) (*domain.Transaction, error)
	Transfer(ctx context.Context, cmd app.TransferCommand) (*domain.Transaction, []domain.DomainEvent, error)
	Deposit(ctx context.Context, cmd app.DepositCommand) (*domain.Transaction, []domain.DomainEvent, error)
	Withdraw(ctx context.Context, cmd app.WithdrawCommand) (*domain.Transaction, []domain.DomainEvent, error)
}

type Handler struct {
	svc Ledger
	now func() time.Time
}

func NewHandler(svc Ledger, now func() time.Time) *Handler {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &Handler{svc: svc, now: now}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) OpenUserAccount(c *gin.Context) {
	var req openUserAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid request body")
		return
	}

	acc, _, err := h.svc.OpenUserAccount(c.Request.Context(), app.OpenUserAccountCommand{
		UserID:   req.UserID,
		Currency: req.Currency,
		At:       h.now(),
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toAccountResponse(acc))
}

func (h *Handler) OpenSystemAccount(c *gin.Context) {
	var req openSystemAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid request body")
		return
	}

	acc, _, err := h.svc.OpenSystemAccount(c.Request.Context(), app.OpenSystemAccountCommand{
		Currency: req.Currency,
		At:       h.now(),
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toAccountResponse(acc))
}

func (h *Handler) GetAccount(c *gin.Context) {
	acc, err := h.svc.GetAccount(c.Request.Context(), domain.AccountID(c.Param("id")))
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAccountResponse(acc))
}

func (h *Handler) Freeze(c *gin.Context)   { h.changeStatus(c, h.svc.Freeze) }
func (h *Handler) Unfreeze(c *gin.Context) { h.changeStatus(c, h.svc.Unfreeze) }
func (h *Handler) Close(c *gin.Context)    { h.changeStatus(c, h.svc.Close) }

func (h *Handler) changeStatus(c *gin.Context, op func(context.Context, app.AccountStatusCommand) (*domain.Account, []domain.DomainEvent, error)) {
	acc, _, err := op(c.Request.Context(), app.AccountStatusCommand{
		AccountID: domain.AccountID(c.Param("id")),
		At:        h.now(),
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAccountResponse(acc))
}

func (h *Handler) Transfer(c *gin.Context) {
	var req transferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid request body")
		return
	}

	tx, _, err := h.svc.Transfer(c.Request.Context(), app.TransferCommand{
		From:        domain.AccountID(req.From),
		To:          domain.AccountID(req.To),
		Amount:      req.Amount,
		Key:         domain.IdempotencyKey(req.Key),
		At:          h.now(),
		Description: req.Description,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toTransactionResponse(tx))
}

func (h *Handler) Deposit(c *gin.Context) {
	var req depositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid request body")
		return
	}

	tx, _, err := h.svc.Deposit(c.Request.Context(), app.DepositCommand{
		To:          domain.AccountID(req.To),
		Amount:      req.Amount,
		Key:         domain.IdempotencyKey(req.Key),
		At:          h.now(),
		Description: req.Description,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toTransactionResponse(tx))
}

func (h *Handler) Withdraw(c *gin.Context) {
	var req withdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBadRequest(c, "invalid request body")
		return
	}

	tx, _, err := h.svc.Withdraw(c.Request.Context(), app.WithdrawCommand{
		From:        domain.AccountID(req.From),
		Amount:      req.Amount,
		Key:         domain.IdempotencyKey(req.Key),
		At:          h.now(),
		Description: req.Description,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toTransactionResponse(tx))
}

func (h *Handler) GetTransaction(c *gin.Context) {
	tx, err := h.svc.GetTransaction(c.Request.Context(), domain.TransactionID(c.Param("id")))
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, toTransactionResponse(tx))
}

var _ Ledger = (*app.LedgerService)(nil)
