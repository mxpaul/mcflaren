package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
	"github.com/lesismal/nbio/logging"
	"github.com/lesismal/nbio/nbhttp"
	"github.com/mxpaul/cancler"
	"github.com/mxpaul/misery"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/mxpaul/mcflaren/internal/model/dialogmod"
	"github.com/mxpaul/mcflaren/internal/model/usermod"
	"github.com/mxpaul/mcflaren/internal/repository/userdb"
	"github.com/mxpaul/mcflaren/internal/usecase/dialoguc"
)

const (
	KEY_AUTH_USER            = "auth_user"
	HEADER_NAME_ACCESS_TOKEN = "X-Access-Token"
	HEADER_NAME_REQUEST_ID   = "X-Request-Id"
	KEY_LOGGER               = "logger"
)

var (
	//ErrInvalidAccessToken = errors.New("invalid access token")
	ErrNoAccessToken = errors.New("no access token")
)

type Config struct {
	ListenAddress string `yaml:"listen_address"`
}

type Delivery interface {
	Serve(canc *cancler.Cancler)
	Shutdown(ctx context.Context)
}

type EchoHttpAPI struct {
	Stat   Stat
	Log    *slog.Logger
	Echo   *echo.Echo
	Engine *nbhttp.Engine
	UserDB userdb.UserDB
	Dialog dialoguc.DialogUsecase
}

type Stat struct {
	ApiHit  *prometheus.CounterVec `misery:"name=api_hit,labels=[method],help='Number of register calls'"`
	ApiOk   *prometheus.CounterVec `misery:"name=api_ok,labels=[method],help='Number of register success'"`
	ApiFail *prometheus.CounterVec `misery:"name=api_fail,labels=[reason],help='Number of register fail'"`
}

type LogAdapter struct{ *slog.Logger }

func (l LogAdapter) Debug(format string, v ...interface{}) { l.Logger.Debug(fmt.Sprintf(format, v...)) }
func (l LogAdapter) Info(format string, v ...interface{})  { l.Logger.Info(fmt.Sprintf(format, v...)) }
func (l LogAdapter) Warn(format string, v ...interface{})  { l.Logger.Warn(fmt.Sprintf(format, v...)) }
func (l LogAdapter) Error(format string, v ...interface{}) { l.Logger.Error(fmt.Sprintf(format, v...)) }

func NewEchoHttpAPI(
	cfg Config,
	userDB userdb.UserDB,
	dialogUC dialoguc.DialogUsecase,
	logger *slog.Logger,
	registry *prometheus.Registry,
) (*EchoHttpAPI, error) {
	e := echo.New()

	logging.SetLogger(LogAdapter{logger})

	engine := nbhttp.NewEngine(nbhttp.Config{
		Network: "tcp",
		Addrs:   []string{cfg.ListenAddress},
		Handler: e,
	})

	s := &EchoHttpAPI{
		UserDB: userDB,
		Dialog: dialogUC,
		Log:    logger,
		Engine: engine,
		Echo:   e,
	}

	e.Use(middleware.Recover())
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		// RequestIDHandler: func(c echo.Context, requestID string) {
		// 	c.Set(KEY_REQUEST_ID, requestID)
		// },
	}))
	e.Use(middleware.Secure())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{}))
	e.Use(s.AuthUser)
	e.POST("/dialog/list", s.HandleDialogList)
	e.POST("/message/send", s.HandleSendMessage)
	e.POST("/message/list", s.HandleMessageList)

	if err := misery.RegisterMetrics(&s.Stat, registry); err != nil {
		return nil, errors.Wrap(err, "metrics register failed")
	}

	return s, nil
}

func (s *EchoHttpAPI) AuthUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		requestID := c.Response().Header().Get(HEADER_NAME_REQUEST_ID)
		logger := s.Log.With(slog.String("request_id", requestID))
		accessToken := c.Request().Header.Get(HEADER_NAME_ACCESS_TOKEN)
		if len(accessToken) == 0 {
			c.NoContent(http.StatusForbidden)
			return ErrNoAccessToken
		}
		user, err := s.UserDB.GetUserByAccessToken(ctx, logger, accessToken)
		if err != nil {
			if errors.Is(err, userdb.ErrNotAuthenticated) {
				c.NoContent(http.StatusForbidden)
			} else {
				c.NoContent(http.StatusInternalServerError)
			}
			return errors.Wrap(err, "auth check failed")
		}
		c.Set(KEY_AUTH_USER, user)
		logger = logger.With(slog.String("user_id", user.ID))
		c.Set(KEY_LOGGER, logger)
		return next(c)
	}
}

func (s *EchoHttpAPI) HandleDialogList(c echo.Context) error {
	ctx := c.Request().Context()
	logger := c.Get(KEY_LOGGER).(*slog.Logger)

	req := DialogListRequest{}
	err := c.Bind(&req)
	if err != nil {
		logger.Error("body parse failed: %v", err)
		return c.JSONBlob(http.StatusBadRequest, []byte(`"error":"bad request}"`))
	}
	user := c.Get(KEY_AUTH_USER).(usermod.User)
	// user, ok := c.Get(KEY_AUTH_USER).(usermod.User)
	// if !ok {
	// 	s.Log.Error("no user from middleware")
	// 	return c.JSONBlob(http.StatusInternalServerError, []byte(`{"error":"internal"}"`))
	// }
	// if user.ID == "" {
	// 	s.Log.Error("no user id from middleware")
	// 	return c.JSONBlob(http.StatusInternalServerError, []byte(`{"error":"internal"}"`))
	// }

	dlg, err := s.Dialog.DialogList(ctx, logger, dialogmod.DialogListRequest{
		OwnerID:        user.ID,
		LastReturnedID: req.LastReturnedID,
		Limit:          req.Limit,
	})
	if err != nil {
		return errors.Wrap(err, "dialog list error")
	}

	resp := NewDialogListResponse(dlg)

	logger.Warn("dialog list", "request", &req, "response", resp)

	return c.JSON(http.StatusOK, resp)
}

func (s *EchoHttpAPI) HandleSendMessage(c echo.Context) error {
	ctx := c.Request().Context()
	logger := c.Get(KEY_LOGGER).(*slog.Logger)

	req := SendMessageRequest{}
	err := c.Bind(&req)
	if err != nil {
		logger.Error("body parse failed: %v", err)
		return c.JSONBlob(http.StatusBadRequest, []byte(`"error":"bad request}"`))
	}
	user := c.Get(KEY_AUTH_USER).(usermod.User)

	messageID, rerr := s.Dialog.SendMessage(ctx, logger, req.Message.ToModel(user.ID))
	if rerr != nil {
		logger.Error("send message fail", "error", rerr.Error())
	}

	resp := NewSendMessageResponse(messageID, rerr)

	logger.Warn("send message", "request", &req, "response", resp)

	return c.JSON(http.StatusOK, resp)
}

func (s *EchoHttpAPI) HandleMessageList(c echo.Context) error {
	ctx := c.Request().Context()
	logger := c.Get(KEY_LOGGER).(*slog.Logger)

	req := MessageListRequest{}
	err := c.Bind(&req)
	if err != nil {
		logger.Error("body parse failed: %v", err)
		return c.JSONBlob(http.StatusBadRequest, []byte(`"error":"bad request}"`))
	}
	user := c.Get(KEY_AUTH_USER).(usermod.User)

	msgResp, rerr := s.Dialog.MessageList(ctx, logger, dialogmod.MessageListRequest{
		OwnerID: user.ID,
		PeerID:  req.PeerID,
		Offset:  req.Offset,
		Limit:   req.Limit,
	})
	if rerr != nil {
		return errors.Wrap(err, "message list error")
	}

	resp := NewMessageListResponse(msgResp, rerr)

	logger.Warn("message list", "request", &req, "response", msgResp)

	return c.JSON(http.StatusOK, resp)
}

func (s *EchoHttpAPI) Serve(canc *cancler.Cancler) {
	s.Log.Info("httpapi start", "listen", s.Engine.Addrs)
	go func() {
		err := s.Engine.Start()
		if err != nil {
			s.Log.Error("nbio.Start failed", slog.String("error", err.Error()))
			canc.Cancel()
			return
		}
		<-canc.Done()
		s.Log.Info("httpapi stop")
	}()
}

func (s *EchoHttpAPI) Shutdown(ctx context.Context) {
	s.Engine.Shutdown(ctx)
}
