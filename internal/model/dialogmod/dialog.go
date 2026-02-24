package dialogmod

import (
	"time"
)

type Dialog struct {
	OwnerID    string
	PeerID     string
	PeerLogin  string
	CreatedUTC time.Time
	UpdatedUTC time.Time
	Hidden     bool
}

type DialogListRequest struct {
	OwnerID        string
	LastReturnedID string
	Limit          int
}

type DialogListResponse struct {
	OwnerID string
	List    []Dialog
	IsLast  bool
}

type Message struct {
	ID       string
	From     string
	To       string
	Text     string
	SendTime time.Time
}

// type SendMessageRequest struct {
// 	Message Message
// }

// type SendMessageResponse struct {
// 	MessageID string
// 	Fail      bool
// 	Fatal     bool
// 	Reason    string
// }

type MessageListRequest struct {
	OwnerID string
	PeerID  string
	Offset  int
	Limit   int
}

type MessageListResponse struct {
	List   []Message
	IsLast bool
}
