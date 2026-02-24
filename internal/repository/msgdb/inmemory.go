package msgdb

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mxpaul/misery"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/mxpaul/mcflaren/internal/model/dialogmod"
)

var ErrInvalidInput = errors.New("invalid input")

type InmemoryConfig struct {
	Dialog []PredefinedDialog `yaml:"dialog"`
}

type PredefinedDialog struct {
	OwnerID       string    `yaml:"owner"`
	PeerID        string    `yaml:"peer"`
	Created       time.Time `yaml:"created"`
	Updated       time.Time `yaml:"updated"`
	Bidirectional bool      `yaml:"bidirectional"`
	Hidden        bool      `yaml:"hidden"`
}

type PoorManStorage struct {
	message map[string]map[string][]dialogmod.Message
	mu      sync.Mutex
}

func NewPoorManStorage() *PoorManStorage {
	return &PoorManStorage{
		message: make(map[string]map[string][]dialogmod.Message, 1000),
	}
}

func (s PoorManStorage) Insert(
	logger *slog.Logger,
	msg dialogmod.Message,
) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	populatedMsg := dialogmod.Message{
		ID:       uuid.NewString(),
		From:     msg.From,
		To:       msg.To,
		Text:     msg.Text,
		SendTime: time.Now(),
	}
	if s.message[msg.From] == nil {
		s.message[msg.From] = make(map[string][]dialogmod.Message, 5)
	}
	if s.message[msg.From][msg.To] == nil {
		s.message[msg.From][msg.To] = make([]dialogmod.Message, 0, 10)
	}
	s.message[msg.From][msg.To] = append(s.message[msg.From][msg.To], populatedMsg)
	return populatedMsg.ID, nil
}

func (s PoorManStorage) Select(
	logger *slog.Logger,
	from string,
	to string,
	offset int,
	limit int,
) ([]dialogmod.Message, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	msgs := s.message[from][to]
	if len(msgs) <= offset {
		return nil, true, nil
	}
	msgs = msgs[:len(msgs)-offset]

	maxLen, isLast := len(msgs), true
	if limit > 0 && limit < maxLen {
		maxLen, isLast = limit, false
	}
	msgs = msgs[len(msgs)-maxLen:]

	list := make([]dialogmod.Message, 0, len(msgs))
	for i := 0; i < len(msgs); i++ {
		list = append(list, msgs[i])
	}

	return list, isLast, nil
}

type InmemoryMessageDB struct {
	Stat    Stat
	Log     *slog.Logger
	dialog  map[string][]dialogmod.Dialog
	message *PoorManStorage
}

func NewInmemoryMessageDB(
	cfg InmemoryConfig,
	logger *slog.Logger,
	registry *prometheus.Registry,
) (*InmemoryMessageDB, error) {
	m := &InmemoryMessageDB{
		Log:     logger,
		dialog:  make(map[string][]dialogmod.Dialog, 2*len(cfg.Dialog)),
		message: NewPoorManStorage(),
	}

	for _, d := range cfg.Dialog {
		m.dialog[d.OwnerID] = append(m.dialog[d.OwnerID],
			dialogmod.Dialog{
				OwnerID:    d.OwnerID,
				PeerID:     d.PeerID,
				CreatedUTC: d.Created,
				UpdatedUTC: d.Updated,
				Hidden:     d.Hidden,
			})
		if !d.Bidirectional {
			continue
		}
		m.dialog[d.PeerID] = append(m.dialog[d.PeerID],
			dialogmod.Dialog{
				OwnerID:    d.PeerID,
				PeerID:     d.OwnerID,
				CreatedUTC: d.Created,
				Hidden:     d.Hidden,
			})
	}

	if err := misery.RegisterMetrics(&m.Stat, registry); err != nil {
		return nil, errors.Wrap(err, "metrics register failed")
	}
	return m, nil
}

func (mdb *InmemoryMessageDB) DialogList(
	ctx context.Context,
	logger *slog.Logger,
	req dialogmod.DialogListRequest,
) (dialogmod.DialogListResponse, error) {
	resp := dialogmod.DialogListResponse{
		OwnerID: req.OwnerID,
	}
	if req.OwnerID == "" {
		return resp, ErrEmptyOwnerID
	}
	dlgList, exist := mdb.dialog[req.OwnerID]
	if !exist {
		resp.IsLast = true
		return resp, nil
	}
	maxListLen := req.Limit
	if maxListLen == 0 {
		maxListLen = len(dlgList)
	}
	//logger.Warn("DialogList: maxlen set", "max_len", maxListLen)
	resp.List = make([]dialogmod.Dialog, 0, maxListLen)
LOOP:
	for i := 0; i < len(dlgList) && len(resp.List) < maxListLen; i++ {
		if i+1 == len(dlgList) {
			resp.IsLast = true
		}
		if dlgList[i].Hidden {
			continue LOOP
		}
		if req.LastReturnedID != "" {
			if strings.Compare(dlgList[i].PeerID, req.LastReturnedID) < 1 {
				continue LOOP
			}
		}
		resp.List = append(resp.List, dlgList[i])
	}
	return resp, nil
}

func (mdb *InmemoryMessageDB) MessageList(
	ctx context.Context,
	logger *slog.Logger,
	req dialogmod.MessageListRequest,
) (resp dialogmod.MessageListResponse, err error) {
	if len(req.OwnerID) == 0 {
		return resp, errors.Wrap(ErrInvalidInput, "empty owner id")
	}
	if len(req.PeerID) == 0 {
		return resp, errors.Wrap(ErrInvalidInput, "empty peer id")
	}
	resp.List, resp.IsLast, err = mdb.message.Select(logger, req.OwnerID, req.PeerID, req.Offset, req.Limit)
	if err != nil {
		return resp, errors.Wrap(err, "select messages failed")
	}
	return
}

func (mdb *InmemoryMessageDB) SendMessage(
	ctx context.Context,
	logger *slog.Logger,
	msg dialogmod.Message,
) (string, error) {
	if len(msg.From) == 0 {
		return "", errors.Wrap(ErrInvalidInput, "empty from user id")
	}
	if len(msg.To) == 0 {
		return "", errors.Wrap(ErrInvalidInput, "empty to user id")
	}
	return mdb.message.Insert(logger, msg)
}
