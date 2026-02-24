package userdb

import (
	"context"
	"log/slog"

	"github.com/mxpaul/misery"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/mxpaul/mcflaren/internal/model/usermod"
)

var ErrNotAuthenticated = errors.New("user not authenticated")

type PredefinedUser struct {
	ID       string   `yaml:"id"`
	Login    string   `yaml:"login"`
	Disabled bool     `yaml:"disabled"`
	Sessions []string `yaml:"sessions"`
}

func (confUser PredefinedUser) ToModel() usermod.User {
	return usermod.User{
		ID:    confUser.ID,
		Login: confUser.Login,
	}
}

type PredefinedUserDB struct {
	Stat     Stat
	Log      *slog.Logger
	sessions map[string]usermod.User
	users    map[string]usermod.User
}

func NewPredefinedUserDB(
	cfg Config,
	logger *slog.Logger,
	registry *prometheus.Registry,
) (*PredefinedUserDB, error) {
	u := &PredefinedUserDB{
		Log:      logger,
		sessions: make(map[string]usermod.User, len(cfg.Users)),
		users:    make(map[string]usermod.User, len(cfg.Users)),
	}

	for _, confUser := range cfg.Users {
		if confUser.Disabled {
			continue
		}
		user := confUser.ToModel()
		u.users[user.ID] = user

		for _, accessToken := range confUser.Sessions {
			if existingUser, seen := u.sessions[accessToken]; seen {
				logger.Error("access token conflict, update existing session", "old_user", existingUser, "update_user", user)
			}
			u.sessions[accessToken] = user
		}

	}

	if err := misery.RegisterMetrics(&u.Stat, registry); err != nil {
		return nil, errors.Wrap(err, "metrics register failed")
	}
	return u, nil
}

func (u *PredefinedUserDB) GetUserByAccessToken(
	ctx context.Context,
	logger *slog.Logger,
	accessToken string,
) (usermod.User, error) {
	if user, found := u.sessions[accessToken]; found {
		return user, nil
	}
	return usermod.User{}, ErrNotAuthenticated
}

func (u *PredefinedUserDB) GetUserList(
	ctx context.Context,
	logger *slog.Logger,
	userIDs []string,
) ([]UserResponse, error) {
	resp := make([]UserResponse, 0, len(userIDs))
	for _, userID := range userIDs {
		user, found := u.users[userID]
		if !found {
			resp = append(resp, UserResponse{Error: ErrUserNotFound})
			continue
		}
		resp = append(resp, UserResponse{User: user})

	}
	return resp, nil
}
