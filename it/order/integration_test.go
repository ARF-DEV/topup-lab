//go:build integration

package order

import (
	"fmt"
	"os"
	"testing"

	"github.com/arf-dev/topup-lab/internal/order"
	orderapp "github.com/arf-dev/topup-lab/internal/order/app"
	orderport "github.com/arf-dev/topup-lab/internal/order/port"
	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentadapter "github.com/arf-dev/topup-lab/internal/payment/adapter"
	paymentapp "github.com/arf-dev/topup-lab/internal/payment/app"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrder(t *testing.T) {
	orderStore, paymentStore := Setup(t)

	ctx := t.Context()
	paymentProvider := paymentadapter.New()
	paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
	orderAdapter := orderport.New(&paymentSvc)
	orderSvc := orderapp.New(&orderStore, &orderAdapter)

	orderId, err := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
		Amount:         decimal.RequireFromString("1000"),
		IdempotencyKey: "1",
		GameID:         1,
	})
	assert.NoError(t, err)

	TearDown(t, orderStore, paymentStore)

	fmt.Println(orderId)
}

func Setup(t *testing.T) (orderstore.Storage, paymentstore.Storage) {
	ctx := t.Context()
	dbName := os.Getenv("POSTGRES_DB")
	dbPassword := os.Getenv("POSTGRES_PASSWORD")
	dbUser := os.Getenv("POSTGRES_USER")

	connStr := fmt.Sprintf("postgresql://%s:%s@localhost:5432/%s?sslmode=disable", dbUser, dbPassword, dbName)
	pgPlatform, err := postgres.Open(ctx, connStr)
	assert.NoError(t, err)
	paymentStore := paymentstore.New(&pgPlatform)
	orderStore := orderstore.New(&pgPlatform)
	assert.NoError(t, paymentStore.Init(ctx))
	assert.NoError(t, orderStore.Init(ctx))
	return orderStore, paymentStore
}

func TearDown(t *testing.T, orderStore orderstore.Storage, paymentStore paymentstore.Storage) {
	ctx := t.Context()
	assert.NoError(t, orderStore.Drop(ctx))
	assert.NoError(t, paymentStore.Drop(ctx))
}
