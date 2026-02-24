package httpapi

import (
	"github.com/mxpaul/mcflaren/internal/model/dialogmod"
	"github.com/mxpaul/mcflaren/internal/pkg/richerror"
)

type ResponseError struct {
	Fatal  bool   `json:"fatal,omitempty"`
	Reason string `json:"reason,omitempty"`
}

func NewResponseError(err *richerror.Error) *ResponseError {
	if err == nil {
		return nil
	}
	return &ResponseError{
		Fatal:  err.IsFatal,
		Reason: err.Label,
	}
}

type DialogListRequest struct {
	LastReturnedID string `json:"last_id"`
	Limit          int    `json:"limit"`
}

type DialogListResponse struct {
	List   []Dialog `json:"dialog"`
	IsLast bool     `json:"is_last"`
}

type Dialog struct {
	ID    string `json:"id"`
	Login string `json:"login"`
}

func NewDialogListResponse(m dialogmod.DialogListResponse) DialogListResponse {
	d := DialogListResponse{
		List:   make([]Dialog, 0, len(m.List)),
		IsLast: m.IsLast,
	}
	for i := 0; i < len(m.List); i++ {
		d.List = append(d.List, Dialog{ID: m.List[i].PeerID, Login: m.List[i].PeerLogin})
	}
	return d
}

type SendMessageRequest struct {
	Message NewMessage `json:"message"`
}

type NewMessage struct {
	PeerID string `json:"peer"`
	Text   string `json:"text"`
}

func (m NewMessage) ToModel(userID string) dialogmod.Message {
	return dialogmod.Message{
		From: userID,
		To:   m.PeerID,
		Text: m.Text,
	}
}

type SendMessageResponse struct {
	MessageID string         `json:"message_id,omitempty"`
	Error     *ResponseError `json:"error,omitempty"`
}

func NewSendMessageResponse(messageID string, err *richerror.Error) SendMessageResponse {
	return SendMessageResponse{
		MessageID: messageID,
		Error:     NewResponseError(err),
	}
}

type MessageListRequest struct {
	PeerID string `json:"peer"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

type MessageListResponse struct {
	List   []Message      `json:"message,omitempty"`
	IsLast bool           `json:"is_last,omitempty"`
	Error  *ResponseError `json:"error,omitempty"`
}

type Message struct {
	ID       string `json:"id"`
	From     string `json:"from"`
	Text     string `json:"text"`
	Time     int64  `json:"time"`
	TimeFrac int64  `json:"frac"`
}

func MessageFromModel(m dialogmod.Message) Message {
	ts := m.SendTime.UTC()
	return Message{
		ID:       m.ID,
		From:     m.From,
		Text:     m.Text,
		Time:     ts.Unix(),
		TimeFrac: int64(ts.Nanosecond()),
	}
}

func NewMessageListResponse(r dialogmod.MessageListResponse, err *richerror.Error) MessageListResponse {
	resp := MessageListResponse{
		IsLast: r.IsLast,
		List:   make([]Message, 0, len(r.List)),
		Error:  NewResponseError(err),
	}
	for i := 0; i < len(r.List); i++ {
		resp.List = append(resp.List, MessageFromModel(r.List[i]))
	}
	return resp
}
