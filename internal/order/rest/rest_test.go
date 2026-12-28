package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/platform/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type OrderServiceFake struct {
	err   error
	calls []string
}

func (s *OrderServiceFake) CreateOrder(ctx context.Context, cmd order.CreateOrderCommand) (int, error) {
	s.calls = append(s.calls, "create_order")
	return 0, s.err
}

func (s *OrderServiceFake) ListOrder(ctx context.Context, cmd order.OrderListCommand) (order.OrderListResult, error) {
	s.calls = append(s.calls, "list_order")
	return order.OrderListResult{}, s.err
}

func TestListOrder(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		w := httptest.NewRecorder()
		o := OrderServiceFake{}

		r := New(&o)
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://testing.com?page=1&size=20", nil)
		r.ListOrder(w, req)

		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response.Response{}))
		assert.Contains(t, o.calls, "list_order")
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("invalid query", func(t *testing.T) {
		w := httptest.NewRecorder()

		o := OrderServiceFake{}
		r := New(&o)
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://testing.com?page=wwadawd&size=20", nil)
		r.ListOrder(w, req)

		res := response.Response{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Len(t, o.calls, 0, "no service call should be made when query is invalid")
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, response.BadRequest, res.Code)
	})
	t.Run("on apiError", func(t *testing.T) {
		w := httptest.NewRecorder()

		o := OrderServiceFake{
			err: response.NewError(response.Conflict, "confict oe"),
		}
		r := New(&o)
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://testing.com?page=1&size=20", nil)
		r.ListOrder(w, req)

		res := response.Response{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Contains(t, o.calls, "list_order")
		assert.Equal(t, http.StatusConflict, w.Code)
		assert.Equal(t, response.Conflict, res.Code)
		assert.Equal(t, "confict oe", res.Message)
	})
	t.Run("on non-apiError", func(t *testing.T) {
		w := httptest.NewRecorder()

		o := OrderServiceFake{
			err: errors.New("waduhhh"), // this error message should not leak to the client
		}
		r := New(&o)
		req := httptest.NewRequestWithContext(t.Context(), "GET", "http://testing.com?page=1&size=20", nil)
		r.ListOrder(w, req)

		res := response.Response{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		assert.Contains(t, o.calls, "list_order")
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, response.InternalError, res.Code)
		assert.Equal(t, string(response.InternalError), res.Message)
	})
}

func TestCreateOrder(t *testing.T) {
	t.Run("success as string", func(t *testing.T) {
		w := httptest.NewRecorder()
		o := OrderServiceFake{}

		r := New(&o)
		body := bytes.NewBufferString(`{
			"amount": "2000",
			"game_id": 1
			}
			`)

		req := httptest.NewRequestWithContext(t.Context(), "POST", "http://testing.com", body)
		req.Header.Add("X-Idempotency-Key", "2323")
		r.CreateOrder(w, req)

		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response.Response{}))
		assert.Contains(t, o.calls, "create_order")
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("success amount as int", func(t *testing.T) {
		w := httptest.NewRecorder()
		o := OrderServiceFake{}

		r := New(&o)
		body := bytes.NewBufferString(`{
			"amount": 2000,
			"game_id": 1
			}
			`)

		req := httptest.NewRequestWithContext(t.Context(), "POST", "http://testing.com", body)
		req.Header.Add("X-Idempotency-Key", "2323")
		r.CreateOrder(w, req)

		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response.Response{}))
		assert.Contains(t, o.calls, "create_order")
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("malformed json", func(t *testing.T) {
		w := httptest.NewRecorder()
		o := OrderServiceFake{}

		r := New(&o)
		body := bytes.NewBufferString(`{
			"amount": 2000,
			"game_id": 1,awdad
			}
			`)

		req := httptest.NewRequestWithContext(t.Context(), "POST", "http://testing.com", body)
		req.Header.Add("X-Idempotency-Key", "2323")
		r.CreateOrder(w, req)

		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response.Response{}))
		assert.NotContains(t, o.calls, "create_order")
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("required X-Idempotency-Key", func(t *testing.T) {
		w := httptest.NewRecorder()
		o := OrderServiceFake{}

		r := New(&o)
		body := bytes.NewBufferString(`{
			"amount": 2000,
			"game_id": 1
			}
			`)

		req := httptest.NewRequestWithContext(t.Context(), "POST", "http://testing.com", body)
		r.CreateOrder(w, req)

		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response.Response{}))
		assert.NotContains(t, o.calls, "create_order")
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
