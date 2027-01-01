package cron

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

		require.Eventually(t, func() bool {
			return len(fps.getCalls()) >= 3
		}, 2*time.Second, time.Millisecond*200)
		cancel()

		n := len(fps.getCalls())
		time.Sleep(time.Millisecond * 500) // no more calls after cancel
		assert.Len(t, fps.getCalls(), n)
	})
}
