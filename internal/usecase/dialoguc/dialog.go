package dialoguc

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/mxpaul/misery"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/mxpaul/mcflaren/internal/model/dialogmod"
	"github.com/mxpaul/mcflaren/internal/model/usermod"
	"github.com/mxpaul/mcflaren/internal/pkg/richerror"
	"github.com/mxpaul/mcflaren/internal/repository/msgdb"
	"github.com/mxpaul/mcflaren/internal/repository/userdb"
)

var (
	ErrGetUserListResponseCountMismatch = errors.New("userdb GetUserList response count mismatch")
)

type Dialog struct {
	UserDB userdb.UserDB
	MsgDB  msgdb.MessageDB
	Stat   Stat
	Log    *slog.Logger
}

func NewDialog(
	userDB userdb.UserDB,
	mDB msgdb.MessageDB,
	logger *slog.Logger,
	registry *prometheus.Registry,
) (*Dialog, error) {
	d := &Dialog{
		UserDB: userDB,
		MsgDB:  mDB,
		Log:    logger,
	}

	if err := misery.RegisterMetrics(&d.Stat, registry); err != nil {
		return nil, errors.Wrap(err, "metrics register failed")
	}
	return d, nil
}

func (d *Dialog) DialogList(
	ctx context.Context,
	logger *slog.Logger,
	req dialogmod.DialogListRequest,
) (dialogmod.DialogListResponse, error) {
	resp, err := d.MsgDB.DialogList(ctx, logger, req)
	if err != nil {
		return resp, errors.Wrap(err, "msgdb dialog list failed")
	}

	if len(resp.List) == 0 {
		return resp, nil
	}

	userIDList := make([]string, 0, len(resp.List))
	for i := 0; i < len(resp.List); i++ {
		userIDList = append(userIDList, resp.List[i].PeerID)
	}

	usersResp, err := d.UserDB.GetUserList(ctx, logger, userIDList)
	if err != nil {
		return resp, errors.Wrap(err, "userdb GetUserList failed")
	}

	userMap := make(map[string]usermod.User, len(usersResp))
	for i := 0; i < len(usersResp); i++ {
		peerID := userIDList[i]
		peerRes := &usersResp[i]
		if peerRes.Error != nil {
			logger.Error("dialog with no-existing user", slog.String("peer_id", peerID))
			continue
		}
		userMap[peerID] = peerRes.User
	}

	for i := 0; i < len(resp.List); i++ {
		user, ok := userMap[resp.List[i].PeerID]
		if ok {
			resp.List[i].PeerLogin = user.Login
		}
	}

	return resp, nil
}

func (d *Dialog) RequireUserExist(
	ctx context.Context,
	logger *slog.Logger,
	userID string,
) *richerror.Error {
	usersResp, err := d.UserDB.GetUserList(ctx, logger, []string{userID})
	if err != nil {
		return richerror.Wrap(err, "internal", "userdb peer load failed")
	}
	if len(usersResp) != 1 {
		return richerror.WrapFatal(
			ErrGetUserListResponseCountMismatch, "internal", fmt.Sprintf("1 != %d", len(usersResp)),
		)
	}
	err = usersResp[0].Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, userdb.ErrUserNotFound):
		return richerror.WrapFatal(err, "invalid_peer_id", "peer not found")
	default:
		return richerror.Wrap(err, "internal", "unexpected")
	}
}

func (d *Dialog) MessageList(
	ctx context.Context,
	logger *slog.Logger,
	req dialogmod.MessageListRequest,
) (resp dialogmod.MessageListResponse, rerr *richerror.Error) {
	if rerr = d.RequireUserExist(ctx, logger, req.PeerID); rerr != nil {
		return resp, rerr.Wrapf("user check [userid:%s]", req.PeerID)
	}

	toPeer, err := d.MsgDB.MessageList(ctx, logger, req)
	if err != nil {
		return resp, rerr.Wrapf("message list to [userid:%s]", req.PeerID)
	}

	fromReq := req
	fromReq.OwnerID, fromReq.PeerID = fromReq.PeerID, fromReq.OwnerID
	fromPeer, err := d.MsgDB.MessageList(ctx, logger, fromReq)
	if err != nil {
		return resp, rerr.Wrapf("message list from [userid:%s]", fromReq.PeerID)
	}

	return mergeTimesortedResponse(toPeer, fromPeer, req.Limit), nil
	//return toPeer, nil
}

func mergeTimesortedResponse(a, b dialogmod.MessageListResponse, limit int) dialogmod.MessageListResponse {
	if len(a.List) == 0 {
		return b
	} else if len(b.List) == 0 {
		return a
	}
	resLen := len(a.List) + len(b.List)
	if limit > 0 && resLen > limit {
		resLen = limit
	}
	resp := dialogmod.MessageListResponse{
		List:   make([]dialogmod.Message, 0, resLen),
		IsLast: false,
	}
	al, bl := a.List, b.List
LOOP:
	for i := 0; i < resLen; i++ {
		switch {
		case len(al) == 0 && len(bl) == 0:
			resp.IsLast = true
			break LOOP
		case len(al) == 0:
			resp.List = append(resp.List, bl[0])
			bl = bl[1:]
		case len(bl) == 0:
			resp.List = append(resp.List, al[0])
			al = al[1:]
		default:
			if al[0].SendTime.Before(bl[0].SendTime) {
				resp.List = append(resp.List, al[0])
				al = al[1:]
			} else {
				resp.List = append(resp.List, bl[0])
				bl = bl[1:]
			}
		}
	}
	if !resp.IsLast && len(resp.List) == len(a.List)+len(b.List) && a.IsLast && b.IsLast {
		resp.IsLast = true
	}
	return resp
}

func (d *Dialog) SendMessage(
	ctx context.Context,
	logger *slog.Logger,
	msg dialogmod.Message,
) (string, *richerror.Error) {
	if err := d.RequireUserExist(ctx, logger, msg.To); err != nil {
		return "", err.Wrapf("[userid:%s]", msg.To)
	}
	messageID, err := d.MsgDB.SendMessage(ctx, logger, msg)
	if err != nil {
		return "", richerror.Wrap(err, "send_message_fail", "msgdb send message failed")
	}

	return messageID, nil
}
