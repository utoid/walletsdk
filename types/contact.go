package types

import (
	"context"
	"encoding/json"
)

type CreateContactReq struct {
	Nickname     string         `json:"nickname"`
	Comment      string         `json:"comment"`
	PayeeAddress string         `json:"payee_address"`
	ToA7         string         `json:"to_a7"`
	PayeeWallet  *TransProtocol `json:"payee_wallet"`
}

type CreateContactAck struct {
}

type ListContactsReq struct {
	Nickname string `json:"nickname,omitempty"`
	ToA7     string `json:"to_a7,omitempty"`
}

type Contact struct {
	Nickname     string          `json:"nickname"`
	Comment      string          `json:"comment"`
	PayeeAddress string          `json:"payee_address"`
	ToA7         string          `json:"to_a7"`
	PayeeWallet  json.RawMessage `json:"payee_wallet"`
}

type ListContactsAck struct {
	Contacts []Contact `json:"contacts"`
}

type DeleteContactReq struct {
	Nickname string `json:"nickname,omitempty"`
	ToA7     string `json:"to_a7,omitempty"`
}

type DeleteContactAck struct{}

const (
	CreateContactPath = "/v1/contacts/create"
	ListContactsPath  = "/v1/contacts/list"
	DeleteContactPath = "/v1/contacts/delete"
)

type ContactInterface interface {
	CreateContact(ctx context.Context, req *CreateContactReq) (*CreateContactAck, error)
	ListContacts(ctx context.Context, req *ListContactsReq) (*ListContactsAck, error)
	DeleteContact(ctx context.Context, req *DeleteContactReq) (*DeleteContactAck, error)
}
