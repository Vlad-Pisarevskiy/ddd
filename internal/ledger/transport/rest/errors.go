package rest

import (
	"FinFlow/internal/ledger/domain"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type errorResponse struct {
	Error string `json:"error"`
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrAccountNotFound),
		errors.Is(err, domain.ErrTransactionNotFound),
		errors.Is(err, domain.ErrSystemAccountNotFound),
		errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound

	case errors.Is(err, domain.ErrVersionConflict),
		errors.Is(err, domain.ErrTransactionExits),
		errors.Is(err, domain.ErrSystemAccountExists):
		return http.StatusConflict

	case errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrSameAccount),
		errors.Is(err, domain.ErrMismatchCurrency),
		errors.Is(err, domain.ErrMismatchingMoneyTypes),
		errors.Is(err, domain.ErrDifferentCurrency),
		errors.Is(err, domain.ErrUnknownCurrency),
		errors.Is(err, domain.ErrCurrencyRequired),
		errors.Is(err, domain.ErrNotUserAccount),
		errors.Is(err, domain.ErrOverdraftLimit),
		errors.Is(err, domain.ErrNotActiveAccount),
		errors.Is(err, domain.ErrFreezeAccount),
		errors.Is(err, domain.ErrUnfreezeAccount),
		errors.Is(err, domain.ErrClosedAccount),
		errors.Is(err, domain.ErrInvalidID),
		errors.Is(err, domain.ErrZeroPosting),
		errors.Is(err, domain.ErrNotEnoughPostings),
		errors.Is(err, domain.ErrNotZeroSum):
		return http.StatusUnprocessableEntity

	default:
		return http.StatusInternalServerError
	}
}

func writeError(c *gin.Context, err error) {
	status := statusForError(err)
	msg := err.Error()
	if status == http.StatusInternalServerError {
		msg = "internal server error"
	}
	c.JSON(status, errorResponse{Error: msg})
}

func writeBadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, errorResponse{Error: msg})
}
