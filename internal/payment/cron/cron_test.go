package cron

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type fakePaymentServce struct {
	mx    sync.Mutex
	calls []string
}

func (fp *fakePaymentServce) StartReconcile(ctx context.Context) {
	fp.mx.Lock()
	fp.calls = append(fp.calls, "start_reconcile")
	fp.mx.Unlock()
}

func (fp *fakePaymentServce) getCalls() []string {
	fp.mx.Lock()
	defer fp.mx.Unlock()
	return fp.calls
}

func TestRun(t *testing.T) {
	t.Run("Run execute reconcile logic per tick and stop when context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		fps := fakePaymentServce{
			mx:    sync.Mutex{},
			calls: []string{},
		}
		cronHandler := NewCronHandler(&fps, 500*time.Millisecond)
		go cronHandler.Run(ctx)

		time.Sleep(3 * 500 * time.Millisecond)
		cancel()

		time.Sleep(500 * time.Millisecond) // sleep for 500 to see if there is more reconcile
		assert.Equal(t, []string{"start_reconcile", "start_reconcile", "start_reconcile"}, fps.getCalls())
	})
}
