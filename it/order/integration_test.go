//go:build integration

package order

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/arf-dev/topup-lab/internal/order"
	orderapp "github.com/arf-dev/topup-lab/internal/order/app"
	orderport "github.com/arf-dev/topup-lab/internal/order/port"
	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	"github.com/arf-dev/topup-lab/internal/payment"
	paymentadapter "github.com/arf-dev/topup-lab/internal/payment/adapter"
	paymentapp "github.com/arf-dev/topup-lab/internal/payment/app"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errGenericProvider = errors.New("generic error message from provider")

type errorProvider struct {
	isNoError bool
	calls     []string
}

func (p *errorProvider) InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal, duration time.Duration) (string, time.Time, error) {
	p.calls = append(p.calls, "initiate_payment")
	if p.isNoError {
		return uuid.New().String(), time.Now().Add(duration), nil
	}
	return "", time.Time{}, errGenericProvider
}

func (p *errorProvider) SetNoError(v bool) {
	p.isNoError = v
}

type spyProvider struct {
	calls []string
	pr    paymentadapter.PaymentProviderNoOp
}

func (p *spyProvider) InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal, duration time.Duration) (string, time.Time, error) {
	p.calls = append(p.calls, "initiate_payment")
	return p.pr.InitiatePayment(ctx, idempotencyKey, amount, duration)
}

func newSpyProvider() spyProvider {
	return spyProvider{
		pr: paymentadapter.New(),
	}
}

func TestCreateOrder(t *testing.T) {
	t.Run("happy path: create order", func(t *testing.T) {
		orderStore, paymentStore := Setup(t)

		ctx := t.Context()
		paymentProvider := newSpyProvider()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		_, err := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("1000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		c, _ := orderStore.CountOrders(ctx)

		assert.NoError(t, err)
		assert.Equal(t, 1, c)
		assert.Contains(t, paymentProvider.calls, "initiate_payment")
	})

	t.Run("create order: sequential call with the same IdempotencyKey and body", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := newSpyProvider()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		// Act
		_, err1 := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("1000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		require.NoError(t, err1)
		payments, err := paymentStore.FindPayments(ctx, 1, 10)
		require.NoError(t, err)
		require.Greater(t, len(payments), 0)
		prev := payments[0]

		_, err2 := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("1000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		require.NoError(t, err2)
		c, _ := orderStore.CountOrders(ctx)
		p, _ := paymentStore.CountPayments(ctx)

		payments, err = paymentStore.FindPayments(ctx, 1, 10)
		require.NoError(t, err)
		require.Greater(t, len(payments), 0)
		item1 := payments[0]

		// Assert
		assert.Len(t, paymentProvider.calls, 1)
		assert.Contains(t, paymentProvider.calls, "initiate_payment")
		assert.Equal(t, 1, c)
		assert.Equal(t, int64(1), p)
		require.NotNil(t, prev.ExpiredAt)
		require.NotNil(t, item1.ExpiredAt)
		require.NotNil(t, prev.ProviderRef)
		require.NotNil(t, item1.ProviderRef)
		assert.EqualValues(t, payment.PaymentStatusPending, prev.Status)
		assert.Equal(t, prev.Status, item1.Status)             // expected status still the same
		assert.Equal(t, *prev.ProviderRef, *item1.ProviderRef) // expected provider ref to not change
	})
	t.Run("create order: sequential call with the same IdempotencyKey but different body", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := paymentadapter.New()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		// Act
		_, err1 := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("1000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		_, err2 := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("2000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		c, _ := orderStore.CountOrders(ctx)
		p, _ := paymentStore.CountPayments(ctx)

		// Assert
		assert.NoError(t, err1)
		assert.Error(t, err2)
		assert.Equal(t, 1, c)
		assert.Equal(t, int64(1), p)
	})
	t.Run("create order: StartReconcile should handle dangling payments due to failure in payment gateway or second insert", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := errorProvider{}
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		// Act
		_, err := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("1000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		require.Error(t, err)
		paymentRows, err := paymentStore.FindPayments(ctx, 1, 10)
		require.NoError(t, err)
		require.Equal(t, 1, len(paymentRows))
		data := paymentRows[0]
		require.NotNil(t, data.ErrorReason)
		require.Equal(t, errGenericProvider.Error(), *data.ErrorReason)
		require.EqualValues(t, payment.PaymentStatusInit, data.Status)
		paymentProvider.SetNoError(true)
		paymentSvc.StartReconcile(ctx)

		// Assert
		paymentRows, err = paymentStore.FindPayments(ctx, 1, 10)
		require.NoError(t, err)
		assert.Equal(t, 1, len(paymentRows))
		data = paymentRows[0]
		require.NotNil(t, data.ErrorReason)
		assert.Equal(t, errGenericProvider.Error(), *data.ErrorReason)
		assert.EqualValues(t, payment.PaymentStatusPending, data.Status)
		require.NotNil(t, data.ProviderRef)
		assert.NotEqual(t, "", *data.ProviderRef)
		require.NotNil(t, data.ExpiredAt)
		assert.NotEqual(t, time.Time{}, *data.ExpiredAt)
	})

	t.Run("create order: error_reason are stored correctly", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := errorProvider{}
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		// Act
		_, err := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
			Amount:         decimal.RequireFromString("1000"),
			IdempotencyKey: "1",
			GameID:         1,
		})
		require.Error(t, err)
		c, _ := orderStore.CountOrders(ctx)
		p, _ := paymentStore.CountPayments(ctx)
		paymentRows, err := paymentStore.FindPayments(ctx, 1, 1)
		require.NoError(t, err)

		// Assert
		assert.Equal(t, 1, c)
		assert.Equal(t, int64(1), p)
		require.Equal(t, 1, len(paymentRows))
		data := paymentRows[0]
		require.NotNil(t, data.ErrorReason)
		assert.Equal(t, errGenericProvider.Error(), *data.ErrorReason)
		require.EqualValues(t, payment.PaymentStatusInit, data.Status)
	})
	t.Run("create order: parallel call with the same IdempotencyKey and body", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := newSpyProvider()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)
		n := 100
		errChan := make(chan error, n)
		defer close(errChan)

		// Act
		wg := sync.WaitGroup{}
		for range n {
			wg.Add(1)
			go func(ctx context.Context) {
				defer wg.Done()
				_, err1 := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
					Amount:         decimal.NewFromInt(int64(1000)),
					IdempotencyKey: "1",
					GameID:         1,
				})
				errChan <- err1
			}(ctx)

		}
		wg.Wait()

		// Assert
		c, _ := orderStore.CountOrders(ctx)
		p, _ := paymentStore.CountPayments(ctx)
		for range n {
			e := <-errChan
			if !assert.NoError(t, e) {
				t.Fatalf("error found: %v", e)
			}
		}
		assert.Equal(t, 1, c)
		assert.Equal(t, int64(1), p)
		assert.Len(t, paymentProvider.calls, 1)
		assert.Contains(t, paymentProvider.calls, "initiate_payment")
	})

	t.Run("create order: parallel call with the same IdempotencyKey but different body", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := newSpyProvider()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)
		n := 100
		errChan := make(chan error, n)
		defer close(errChan)

		// Act
		wg := sync.WaitGroup{}
		for i := range n {
			wg.Add(1)
			go func(ctx context.Context) {
				defer wg.Done()
				_, err1 := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
					Amount:         decimal.NewFromInt(int64(1000 * i)),
					IdempotencyKey: "1",
					GameID:         1,
				})
				errChan <- err1
			}(ctx)

		}
		wg.Wait()

		// Assert
		c, _ := orderStore.CountOrders(ctx)
		p, _ := paymentStore.CountPayments(ctx)
		success := 0
		fail := 0
		for range n {
			e := <-errChan
			if e == nil {
				success++
			} else {
				fail++
			}
		}

		assert.Equal(t, 1, success, "success operations should be equal to 1")
		assert.Equal(t, n-1, fail, "fail operations should be equal to n-1")
		assert.Equal(t, 1, c)
		assert.Equal(t, int64(1), p)
		assert.Len(t, paymentProvider.calls, 1)
		assert.Contains(t, paymentProvider.calls, "initiate_payment")
	})
}

func TestListOrder(t *testing.T) {
	t.Run("list order success", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := paymentadapter.New()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		// Act
		res, err := orderSvc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 2,
		})

		// Assert
		require.NoError(t, err)
		assert.Equal(t, int64(1), res.Meta.Page) // only checks the meta calculation
		assert.Equal(t, int64(0), res.Meta.TotalPage)
		assert.Equal(t, int64(0), res.Meta.TotalSize)
		assert.Equal(t, int64(2), res.Meta.Size)
	})
	t.Run("combination of all pages == full set of orders, and the sort orders are descending by id", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := paymentadapter.New()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)
		orderCmds := []order.CreateOrderCommand{
			{
				Amount:         decimal.RequireFromString("1000"),
				IdempotencyKey: "1",
				GameID:         1,
			},
			{
				Amount:         decimal.RequireFromString("1000"),
				IdempotencyKey: "3",
				GameID:         1,
			},
			{
				Amount:         decimal.RequireFromString("1000"),
				IdempotencyKey: "5",
				GameID:         1,
			},
			{
				Amount:         decimal.RequireFromString("1000"),
				IdempotencyKey: "22",
				GameID:         1,
			},
		}
		for _, v := range orderCmds {
			_, err := orderSvc.CreateOrder(ctx, v)
			require.NoError(t, err)
		}

		// Act
		res1, err := orderSvc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 2,
		})
		require.NoError(t, err)
		res2, err := orderSvc.ListOrder(ctx, order.OrderListCommand{
			Page: 2,
			Size: 2,
		})
		require.NoError(t, err)

		// Assert
		expectedIDs := []int64{
			4, 3, 2, 1,
		}
		actualIDs := []int64{}
		for _, o := range append(res1.Items, res2.Items...) {
			actualIDs = append(actualIDs, o.ID)
		}
		assert.Equal(t, expectedIDs, actualIDs, "res1 + res2 should equal the full set of data")
		assert.Greater(t, actualIDs[0], actualIDs[2], "sort order are descending")
	})

	t.Run("list order should return items in consistent ordering between calls", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := paymentadapter.New()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)
		for i := range 100 {
			_, err := orderSvc.CreateOrder(ctx, order.CreateOrderCommand{
				Amount:         decimal.RequireFromString("1000"),
				IdempotencyKey: strconv.Itoa(i),
				GameID:         1,
			})
			require.NoError(t, err)
		}

		// Act
		res1, err := orderSvc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 13,
		})

		require.NoError(t, err)
		b, err := orderStore.UpdateOrderStatus(ctx, 3, order.Paid)
		require.True(t, b)
		require.NoError(t, err)
		b, err = orderStore.UpdateOrderStatus(ctx, 5, order.Paid)
		require.True(t, b)
		require.NoError(t, err)

		res2, err := orderSvc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 13,
		})
		require.NoError(t, err)

		// Assert
		listIds1 := []int64{}
		listIds2 := []int64{}
		for _, o := range res1.Items {
			listIds1 = append(listIds1, o.ID)
		}
		for _, o := range res2.Items {
			listIds2 = append(listIds2, o.ID)
		}
		assert.Equal(t, listIds1, listIds2, "ordering should be consistent across calls")
	})
	t.Run("list order page 0", func(t *testing.T) {
		// Arrange
		orderStore, paymentStore := Setup(t)
		ctx := t.Context()
		paymentProvider := paymentadapter.New()
		paymentSvc := paymentapp.New(&paymentProvider, &paymentStore)
		orderAdapter := orderport.New(&paymentSvc)
		orderSvc := orderapp.New(&orderStore, &orderAdapter)

		// Act
		res, err := orderSvc.ListOrder(ctx, order.OrderListCommand{
			Page: 0,
			Size: 0,
		})

		// Assert
		require.NoError(t, err)                  // should return no error
		assert.Equal(t, int64(1), res.Meta.Page) // only checks the meta calculation
		assert.Equal(t, int64(1), res.Meta.Size)
		assert.Equal(t, int64(0), res.Meta.TotalPage)
		assert.Equal(t, int64(0), res.Meta.TotalSize)
		assert.Len(t, res.Items, 0)
	})
}

func Setup(t *testing.T) (orderstore.Storage, paymentstore.Storage) {
	ctx := t.Context()
	dbName := os.Getenv("POSTGRES_DB")
	dbPassword := os.Getenv("POSTGRES_PASSWORD")
	dbUser := os.Getenv("POSTGRES_USER")

	connStr := fmt.Sprintf("postgresql://%s:%s@localhost:5432/%s?sslmode=disable", dbUser, dbPassword, dbName)
	pgPlatform, err := postgres.Open(ctx, connStr)
	require.NoError(t, err)
	paymentStore := paymentstore.New(&pgPlatform)
	orderStore := orderstore.New(&pgPlatform)

	TearDown(t, orderStore, paymentStore)
	err = paymentStore.Init(ctx)
	if !assert.NoError(t, err) {
		t.Fatalf("error on init paymentStore: %v", err)
	}
	err = orderStore.Init(ctx)
	if !assert.NoError(t, err) {
		t.Fatalf("error on init orderStore: %v", err)
	}

	// Register TearDown
	t.Cleanup(func() {
		TearDown(t, orderStore, paymentStore)
	})
	return orderStore, paymentStore
}

func TearDown(t *testing.T, orderStore orderstore.Storage, paymentStore paymentstore.Storage) {
	ctx := context.Background()
	require.NoError(t, orderStore.Drop(ctx))
	require.NoError(t, paymentStore.Drop(ctx))
}
