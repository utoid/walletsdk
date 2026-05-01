package types

import "context"

type StatusReq struct {
}

type StatusAck struct {
	CurrentHeight int64  `db:"current_height"`
	A7            string `json:"a7"`
}

const (
	StatusPath = "/v1/status"
)

type StatusInterface interface {
	Status(ctx context.Context, req *StatusReq) (*StatusAck, error)
}
