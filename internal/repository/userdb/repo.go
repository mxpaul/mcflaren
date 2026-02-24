package userdb

import (
	"context"
	"log/slog"

	"github.com/pkg/errors"

	"github.com/mxpaul/mcflaren/internal/model/usermod"
)

var ErrUserNotFound = errors.New("user not found")

type UserResponse struct {
	Error error
	User  usermod.User
}

type UserDB interface {
	GetUserByAccessToken(
		ctx context.Context,
		logger *slog.Logger,
		accessToken string,
	) (usermod.User, error)
	GetUserList(
		ctx context.Context,
		logger *slog.Logger,
		userIDs []string,
	) ([]UserResponse, error)
}

type Stat struct {
	//ApiHit  *prometheus.CounterVec `misery:"name=api_hit,labels=[method],help='Number of register calls'"`
}

type Config struct {
	Users []PredefinedUser `yaml:"users"`
}
