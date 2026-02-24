package app

import (
	"context"
	"log/slog"

	"github.com/mxpaul/cancler"
	"github.com/mxpaul/misery"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/mxpaul/mcflaren/internal/delivery/httpapi"
	"github.com/mxpaul/mcflaren/internal/repository/msgdb"
	"github.com/mxpaul/mcflaren/internal/repository/userdb"
	"github.com/mxpaul/mcflaren/internal/usecase/dialoguc"
)

type App struct {
	Config   Config
	Log      *slog.Logger
	Registry *prometheus.Registry
	Stat     Stat
	HttpAPI  httpapi.Delivery
}

type Stat struct {
	WakeCounter *prometheus.CounterVec `misery:"name=wake_up_counter,labels=[sleeper_ident],help='Number of sleeper wakeups'"`
}

func (a *App) Configure(
	cfg Config,
	logger *slog.Logger,
	registry *prometheus.Registry,
) (err error) {
	a.Config = cfg
	a.Log = logger
	a.Registry = registry

	if err = misery.RegisterMetrics(&a.Stat, registry); err != nil {
		return errors.Wrap(err, "counter register failed")
	}

	userDB, err := userdb.NewPredefinedUserDB(cfg.UserDB, logger, registry)
	if err != nil {
		return errors.Wrap(err, "userdb init failed")
	}

	msgDB, err := msgdb.NewInmemoryMessageDB(cfg.MsgDB, logger, registry)
	if err != nil {
		return errors.Wrap(err, "msgdb init failed")
	}

	dialog, err := dialoguc.NewDialog(userDB, msgDB, logger, registry)
	if err != nil {
		return errors.Wrap(err, "msgdb init failed")
	}

	if a.HttpAPI, err = httpapi.NewEchoHttpAPI(cfg.HttpAPI, userDB, dialog, logger, registry); err != nil {
		return errors.Wrap(err, "httpapi init failed")
	}

	return nil
}

func (a *App) Spawn(canc *cancler.Cancler) {
	a.HttpAPI.Serve(canc)
}

func (a *App) Shutdown(ctx context.Context) {
	go a.HttpAPI.Shutdown(ctx)
}
