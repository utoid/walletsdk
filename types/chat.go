package types

import (
	"context"
	"encoding/json"
)

type SendChatReq struct {
	ID           string          `json:"id"`
	From         string          `json:"from"`
	To           string          `json:"to"`
	Body         string          `json:"body"`
	Scope        string          `json:"scope,omitempty"`
	GroupID      string          `json:"group_id,omitempty"`
	Kind         string          `json:"kind,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	VectorClock  VectorClock     `json:"vector_clock,omitempty"`
	SyncSender   *TransProtocol  `json:"sync_sender,omitempty"`
	SyncReceiver *TransProtocol  `json:"sync_receiver,omitempty"`
	Signature    string          `json:"signature,omitempty"`
}

type SendChatAck struct {
	Message ChatMessage `json:"message"`
}

type ChatMessage struct {
	ID           string          `json:"id"`
	Seq          int64           `json:"seq,omitempty"`
	From         string          `json:"from"`
	To           string          `json:"to"`
	Body         string          `json:"body"`
	CreatedAt    int64           `json:"created_at"`
	DeliveredAt  int64           `json:"delivered_at"`
	Scope        string          `json:"scope,omitempty"`
	GroupID      string          `json:"group_id,omitempty"`
	Kind         string          `json:"kind,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	VectorClock  VectorClock     `json:"vector_clock,omitempty"`
	SyncSender   json.RawMessage `json:"sync_sender,omitempty"`
	SyncReceiver json.RawMessage `json:"sync_receiver,omitempty"`
	Signature    string          `json:"signature,omitempty"`
}

type ListChatReq struct {
	Peer      string `json:"peer,omitempty"`
	Group     string `json:"group,omitempty"`
	Scope     string `json:"scope,omitempty"`
	Limit     uint32 `json:"limit,omitempty"`
	Before    int64  `json:"before,omitempty"`
	After     int64  `json:"after,omitempty"`
	BeforeSeq int64  `json:"before_seq,omitempty"`
	AfterSeq  int64  `json:"after_seq,omitempty"`
}

type ListChatAck struct {
	Messages []ChatMessage `json:"messages"`
}

type VectorClock map[string]uint64

type SyncClockDemand struct {
	Scope       string      `json:"scope,omitempty"`
	GroupID     string      `json:"group_id,omitempty"`
	VectorClock VectorClock `json:"vector_clock"`
}

type ChatSyncRequest struct {
	Messages []ChatMessage     `json:"messages"`
	Requests []SyncClockDemand `json:"requests,omitempty"`
}

type ChatSyncAck struct {
	Failed   []string      `json:"failed"`
	Messages []ChatMessage `json:"messages,omitempty"`
}

const (
	SendChatPath   = "/v1/chat/send"
	ListChatPath   = "/v1/chat/list"
	SyncChatToPeer = "/v1/chat/sync_peer"
)

const (
	ChatScopeDirect = "direct"
	ChatScopeGroup  = "group"
)

const (
	ChatKindDirect             = "direct_message"
	ChatKindContact            = "contact_update"
	ChatKindContactRequest     = "contact_request"
	ChatKindContactResponse    = "contact_response"
	ChatKindContactInfoRequest = "contact_info_request"
	ChatKindPing               = "ping"
	ChatKindPong               = "pong"
	ChatKindBinary             = "binary"
	ChatKindGroupMsg           = "group_message"
	ChatKindDescriptor         = "group_descriptor"
	ChatKindLeave              = "group_leave"
	ChatKindEmpty              = "group_empty"
)

type ChatInterface interface {
	SendChat(ctx context.Context, req *SendChatReq) (*SendChatAck, error)
	ListChat(ctx context.Context, req *ListChatReq) (*ListChatAck, error)
	SyncChat(ctx context.Context, req *ChatSyncRequest) (*ChatSyncAck, error)
}
