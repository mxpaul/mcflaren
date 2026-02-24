package msgdb

import (
	"context"
	"log/slog"

	"github.com/pkg/errors"

	"github.com/mxpaul/mcflaren/internal/model/dialogmod"
)

var (
	ErrEmptyOwnerID = errors.New("empty owner id")
)

type MessageDB interface {
	DialogList(
		ctx context.Context,
		logger *slog.Logger,
		req dialogmod.DialogListRequest,
	) (dialogmod.DialogListResponse, error)
	MessageList(
		ctx context.Context,
		logger *slog.Logger,
		req dialogmod.MessageListRequest,
	) (dialogmod.MessageListResponse, error)
	SendMessage(
		ctx context.Context,
		logger *slog.Logger,
		msg dialogmod.Message,
	) (string, error)
}

type Stat struct {
	//ApiHit  *prometheus.CounterVec `misery:"name=api_hit,labels=[method],help='Number of register calls'"`
}
