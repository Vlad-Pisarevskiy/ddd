package rest_test

import (
	"FinFlow/internal/ledger/app"
	"FinFlow/internal/ledger/infra/idgen"
	"FinFlow/internal/ledger/infra/memory"
	"FinFlow/internal/ledger/transport/rest"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newServer() http.Handler {
	accounts := memory.NewAccountRepository()
	txns := memory.NewTransactionRepository()
	uow := memory.NewUnitOfWork(accounts, txns)
	svc := app.NewLedgerService(uow, idgen.UUIDGenerator{})
	return rest.NewRouter(rest.NewHandler(svc, nil))
}

func do(t *testing.T, srv http.Handler, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var out map[string]any
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
	}
	return rec, out
}

func TestHTTP_DepositTransferWithdrawFlow(t *testing.T) {
	srv := newServer()

	rec, _ := do(t, srv, http.MethodPost, "/accounts/system", `{"currency":"USD"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	rec, u1 := do(t, srv, http.MethodPost, "/accounts/user", `{"user_id":"u-1","currency":"USD"}`)
	require.Equal(t, http.StatusCreated, rec.Code)
	rec, u2 := do(t, srv, http.MethodPost, "/accounts/user", `{"user_id":"u-2","currency":"USD"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	id1 := u1["id"].(string)
	id2 := u2["id"].(string)

	rec, _ = do(t, srv, http.MethodPost, "/deposit", `{"to":"`+id1+`","amount":5000,"key":"d1"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	rec, _ = do(t, srv, http.MethodPost, "/transfer", `{"from":"`+id1+`","to":"`+id2+`","amount":2000,"key":"t1"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	rec, _ = do(t, srv, http.MethodPost, "/withdraw", `{"from":"`+id2+`","amount":1000,"key":"w1"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	_, got1 := do(t, srv, http.MethodGet, "/accounts/"+id1, "")
	_, got2 := do(t, srv, http.MethodGet, "/accounts/"+id2, "")
	assert.EqualValues(t, 3000, got1["balance"])
	assert.EqualValues(t, 1000, got2["balance"])
}

func TestHTTP_Idempotency(t *testing.T) {
	srv := newServer()

	do(t, srv, http.MethodPost, "/accounts/system", `{"currency":"USD"}`)
	_, u1 := do(t, srv, http.MethodPost, "/accounts/user", `{"user_id":"u-1","currency":"USD"}`)
	id1 := u1["id"].(string)

	do(t, srv, http.MethodPost, "/deposit", `{"to":"`+id1+`","amount":5000,"key":"same"}`)
	do(t, srv, http.MethodPost, "/deposit", `{"to":"`+id1+`","amount":9999,"key":"same"}`)

	_, got := do(t, srv, http.MethodGet, "/accounts/"+id1, "")
	assert.EqualValues(t, 5000, got["balance"])
}

func TestHTTP_ErrorMapping(t *testing.T) {
	srv := newServer()

	rec, _ := do(t, srv, http.MethodGet, "/accounts/does-not-exist", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)

	rec, _ = do(t, srv, http.MethodPost, "/accounts/user", `{"user_id":"x","currency":"XYZ"}`)
	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

	rec, _ = do(t, srv, http.MethodPost, "/accounts/user", `{bad json`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	do(t, srv, http.MethodPost, "/accounts/system", `{"currency":"USD"}`)
	rec, _ = do(t, srv, http.MethodPost, "/accounts/system", `{"currency":"USD"}`)
	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestHTTP_OverdraftRollback(t *testing.T) {
	srv := newServer()

	do(t, srv, http.MethodPost, "/accounts/system", `{"currency":"USD"}`)
	_, u1 := do(t, srv, http.MethodPost, "/accounts/user", `{"user_id":"u-1","currency":"USD"}`)
	id1 := u1["id"].(string)

	do(t, srv, http.MethodPost, "/deposit", `{"to":"`+id1+`","amount":3000,"key":"d1"}`)

	rec, _ := do(t, srv, http.MethodPost, "/withdraw", `{"from":"`+id1+`","amount":999999,"key":"w1"}`)
	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

	_, got := do(t, srv, http.MethodGet, "/accounts/"+id1, "")
	assert.EqualValues(t, 3000, got["balance"])
}
