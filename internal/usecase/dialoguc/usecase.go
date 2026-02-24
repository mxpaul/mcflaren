package dialoguc

import (
	"context"
	"log/slog"

	"github.com/mxpaul/mcflaren/internal/model/dialogmod"
	"github.com/mxpaul/mcflaren/internal/pkg/richerror"
)

type Stat struct {
	//ApiHit  *prometheus.CounterVec `misery:"name=api_hit,labels=[method],help='Number of register calls'"`
}

type DialogUsecase interface {
	DialogList(
		ctx context.Context,
		logger *slog.Logger,
		req dialogmod.DialogListRequest,
	) (dialogmod.DialogListResponse, error)
	MessageList(
		ctx context.Context,
		logger *slog.Logger,
		req dialogmod.MessageListRequest,
	) (dialogmod.MessageListResponse, *richerror.Error)
	SendMessage(
		ctx context.Context,
		logger *slog.Logger,
		msg dialogmod.Message,
	) (string, *richerror.Error)
}
