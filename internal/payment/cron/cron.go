package cron

import (
	"context"
	"time"
)

type PaymentService interface {
	StartReconcile(ctx context.Context)
}

type CronHandler struct {
	paymentSvc PaymentService
	tick       time.Duration
}

func NewCronHandler(ps PaymentService, tick time.Duration) CronHandler {
	return CronHandler{
		paymentSvc: ps,
		tick:       tick,
	}
}

func (ch CronHandler) Run(ctx context.Context) {
	tick := time.NewTicker(ch.tick)
	for {
		select {
		case <-tick.C:
			ch.paymentSvc.StartReconcile(ctx)
		case <-ctx.Done():
			return
		}
	}
}
