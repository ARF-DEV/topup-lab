// Package rest
package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strconv"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/platform/http/response"
	"github.com/go-chi/chi/v5"
)

type OrderService interface {
	CreateOrder(ctx context.Context, cmd order.CreateOrderCommand) (int, error)
	ListOrder(ctx context.Context, cmd order.OrderListCommand) (order.OrderListResult, error)
}

type Rest struct {
	orderSvc OrderService
}

func New(orderSvc OrderService) Rest {
	return Rest{
		orderSvc: orderSvc,
	}
}

func (rest *Rest) Register(r chi.Router) (err error) {
	rT := reflect.TypeOf(r)
	if rT.Kind() != reflect.Pointer {
		return errors.New("r must be a pointer to a chi.Router implementation")
	}

	r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("Hello world\n"))
	})
	r.Get("/orders", rest.ListOrder)
	r.Post("/orders", rest.CreateOrder)
	return
}

func (rest *Rest) ListOrder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dto, err := rest.parseListOrderRequest(r)
	if err != nil {
		response.SendError(w, err)
		return
	}

	result, err := rest.orderSvc.ListOrder(ctx, order.OrderListCommand{
		Page: dto.Page,
		Size: dto.Size,
	})
	if err != nil {
		response.SendError(w, err)
		return
	}

	response.Send(w, response.OK, "success", result)
}

func (rest *Rest) parseListOrderRequest(r *http.Request) (dto order.OrderListDto, err error) {
	q := r.URL.Query()
	pageStr := q.Get("page")
	sizeStr := q.Get("size")

	dto.Page, err = strconv.ParseInt(pageStr, 10, 64)
	if err != nil {
		log.Println("[order][parseListOrderRequest] ParseInt on page:", err)
		return dto, response.NewError(response.BadRequest, "Bad Request")
	}

	dto.Size, err = strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		log.Println("[order][parseListOrderRequest] ParseInt on size:", err)
		return dto, response.NewError(response.BadRequest, "Bad Request")
	}

	return dto, nil
}

func (rest *Rest) CreateOrder(w http.ResponseWriter, r *http.Request) {
	req, err := rest.parseCreateOrderRequest(r)
	if err != nil {
		log.Printf("error when parsing json string %v", err)
		response.SendError(w, response.NewError(response.BadRequest, err.Error()))
		return
	}

	orderID, err := rest.orderSvc.CreateOrder(r.Context(), order.CreateOrderCommand{
		GameID:         req.GameID,
		Amount:         req.Amount,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		response.SendError(w, err)
		return
	}

	response.Send(w, response.OK, "order created", orderID)
}

func (rest *Rest) parseCreateOrderRequest(r *http.Request) (order.CreateOrderRequest, error) {
	o := order.CreateOrderRequest{}
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		return order.CreateOrderRequest{}, err
	}

	o.IdempotencyKey = r.Header.Get("X-Idempotency-Key")
	if o.IdempotencyKey == "" {
		return order.CreateOrderRequest{}, fmt.Errorf("X-Idempotency-Key is required")
	}
	return o, nil
}
