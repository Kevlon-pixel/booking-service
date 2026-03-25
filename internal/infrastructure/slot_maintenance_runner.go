package infrastructure

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

type slotMaintenanceService interface {
	FillHorizonEdge(ctx context.Context) error
}

type SlotMaintenanceRunner struct {
	service  slotMaintenanceService
	interval time.Duration
	logger   *zap.Logger

	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
}

func NewSlotMaintenanceRunner(service slotMaintenanceService, interval time.Duration, logger *zap.Logger) *SlotMaintenanceRunner {
	if service == nil || interval <= 0 {
		return nil
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &SlotMaintenanceRunner{
		service:  service,
		interval: interval,
		logger:   logger,
		done:     make(chan struct{}),
	}
}

func (r *SlotMaintenanceRunner) Start() {
	if r == nil {
		return
	}

	r.once.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		r.cancel = cancel

		go r.run(ctx)
	})
}

func (r *SlotMaintenanceRunner) run(ctx context.Context) {
	defer close(r.done)

	r.runOnce(ctx)

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.runOnce(ctx)
		}
	}
}

func (r *SlotMaintenanceRunner) runOnce(ctx context.Context) {
	if err := r.service.FillHorizonEdge(ctx); err != nil && ctx.Err() == nil {
		r.logger.Error("slot maintenance failed", zap.Error(err))
	}
}

func (r *SlotMaintenanceRunner) Stop(ctx context.Context) error {
	if r == nil {
		return nil
	}

	if r.cancel != nil {
		r.cancel()
	}

	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
