package cron

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type fakePaymentServce struct {
	calls []string
}

func (fp *fakePaymentServce) StartReconcile(ctx context.Context) {
	fp.calls = append(fp.calls, "start_reconcile")
}

func TestRun(t *testing.T) {
	t.Run("Run execute reconcile logic per tick and stop when context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		fps := fakePaymentServce{}
		cronHandler := NewCronHandler(&fps, 500*time.Millisecond)
		go cronHandler.Run(ctx)

		time.Sleep(3 * 500 * time.Millisecond)
		cancel()

		time.Sleep(500 * time.Millisecond) // sleep for 500 to see if there is more reconcile
		assert.Equal(t, []string{"start_reconcile", "start_reconcile", "start_reconcile"}, fps.calls)
	})
}
