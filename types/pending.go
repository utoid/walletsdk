package types

import "context"

type ListPendingReq struct {
	After int64 `json:"after"` //unix epoch
}

type PendingItem struct {
	SourceID string `db:"source_id"`
	Hash     string `db:"hash"`
	Height   int64  `db:"height"`
	Operate  int    `db:"operate"`
	LockTime int64  `db:"lock_time"`
	CreateAt int64  `db:"create_at"`
	Status   int    `db:"status"`
	Error    string `db:"error"`
	//Disable  bool   `db:"disable"`
	Amount uint64 `db:"amount"`
}

type ListPendingAck struct {
	CurrentHeight int64        `db:"current_height"`
	Tasks         []PendingItem
}

const (
	ListPendingPath = "/v1/pending/list"
)

type PendingInterface interface {
	ListPending(ctx context.Context, req *ListPendingReq) (*ListPendingAck, error)
}

const (
	CashToCheque = iota + 1
	ChequeToStake
	StakeRedeem
	StakeBurn
	ChequeCommit
	ChequeToCheque
)

const (
	PendingStatusPending = iota + 1
	PendingStatusConfirmed
	PendingStatusFailed
)
