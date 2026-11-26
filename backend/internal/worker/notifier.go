package worker

import (
	"context"
	"log/slog"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type LogNotifier struct {
	Log *slog.Logger
}

func (n LogNotifier) NotifyPaid(ctx context.Context, order domain.Order) {
	_ = ctx
	if n.Log == nil {
		return
	}
	n.Log.InfoContext(ctx, commons.LogEventOrderPaidQueued, commons.LogAttrs(ctx, nil,
		commons.LogAttrOrderID, order.ID,
		commons.LogAttrPayment, order.PaymentProvider,
		commons.LogAttrItems, len(order.Items),
		commons.LogAttrOrderState, order.Status,
	)...)
}
