package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	portsrepo "github.com/dioeng/ecommerce-challenge/internal/ports/repository"
	"golang.org/x/sync/errgroup"
)

type ExpiryWorker struct {
	Orders  portsrepo.Order
	Log     *slog.Logger
	Workers int
}

func (w ExpiryWorker) RunOnce(ctx context.Context) (int, error) {
	ids, err := w.Orders.ListExpiredPendingIDs(ctx, time.Now())
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}

	workers := w.Workers
	if workers < 1 {
		workers = 4
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(workers)

	var (
		mu   sync.Mutex
		done int
	)
	for _, id := range ids {
		orderID := id
		g.Go(func() error {
			if err := w.Orders.ReleaseOrder(gctx, orderID, domain.OrderStatusExpired); err != nil {
				if w.Log != nil {
					w.Log.Error(commons.LogEventExpireOrderFailed, commons.LogAttrOrderID, orderID, commons.LogAttrError, err)
				}
				return err
			}
			mu.Lock()
			done++
			mu.Unlock()
			return nil
		})
	}
	err = g.Wait()
	return done, err
}

func (w ExpiryWorker) Start(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := w.RunOnce(ctx)
				if err != nil && w.Log != nil {
					w.Log.Error(commons.LogEventExpiryWorkerFailed, commons.LogAttrError, err)
				}
				if n > 0 && w.Log != nil {
					w.Log.Info(commons.LogEventExpiredPendingOrders, commons.LogAttrCount, n)
				}
			}
		}
	}()
}
