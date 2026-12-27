package response

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSendSetsJSONContentType(t *testing.T) {
	rec := httptest.NewRecorder()
	Send(rec, OK, "success", map[string]int{"id": 1})

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"code":"OK","message":"success","data":{"id":1}}`, rec.Body.String())
}

func TestSendErrorMapsStatusAndSetsJSONContentType(t *testing.T) {
	rec := httptest.NewRecorder()
	SendError(rec, NewError(Conflict, "conflict on the same idempotency key"))

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"code":"Conflict","message":"conflict on the same idempotency key","data":null}`, rec.Body.String())
}
