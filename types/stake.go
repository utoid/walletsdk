package types

import "context"

type CreateStakeReq struct {
	Amount    uint64   `json:"amount"`               // Amount to stake in satoshis
	LockTime  int64    `json:"lock_time"`            // Lock time in seconds, 0 means no lock
	ChequeIds []string `json:"cheque_ids,omitempty"` // Optional, list of cheque IDs to use for staking
	Fees      uint64   `json:"fees"`
	Force     bool     `json:"force"` //optional, only for force use the specific fee
}

type CreateStakeAck struct {
	ID string `json:"id"` // ID of the created stake
}

type UpdateStakeFeeReq struct {
	ID  string `json:"id"`
	Fee uint64 `json:"fee"`
}

type UpdateStakeFeeAck struct {
}

type ListStakeReq struct {
	// time format RFC3339
	CreateAfter    string `json:"create_after,omitempty"`
	CreateBefore   string `json:"create_before,omitempty"`
	IncludePending bool   `json:"include_pending,omitempty"`
	// filter by lock time, more than or equal, in blocks
	LockTime int64 `json:"lock_time,omitempty"`
	// filter by amount, more than or equal
	Amount uint64 `json:"amount"`
}

type StakeData struct {
	ID       string `json:"id"` // ID of the stake
	Pubkey   string `json:"pub_key"`
	Outpoint string `json:"outpoint"`  // Outpoint of the stake
	Amount   uint64 `json:"amount"`    // Amount staked in satoshis
	LockTime int64  `json:"lock_time"` // Lock time in seconds
	//Inuse           bool   `json:"in_use"`          // Whether the stake is in use
	RedeemedAt int64  `json:"redeemed_at"` // Redeemed time in nanoseconds, 0 means not redeemed
	RedeemHash string `json:"redeem_hash"` // Redeem transaction hash, empty if not redeemed

	State  int    `json:"state"`
	Height uint64 `json:"height"`
}

type ListStakeAck struct {
	Stakes []StakeData `json:"stakes"` // List of stakes
}

type RedeemStakeReq struct {
	ID    string `json:"id"` // ID of the stake to redeem
	Fee   uint64 `json:"fee"`
	Force bool   `json:"force"`
}

type RedeemStakeAck struct {
	Hash string `json:"hash"` // Hash of the redeem transaction
}

type StakeBalanceReq struct {
	// no fields
}

type BalanceItem struct {
	Amount uint64 `json:"amount"` // Amount amount in satoshis
	Count  uint64 `json:"count"`  // Number of items
}

type StakeBalanceAck struct {
	CurrentHeight int64       `json:"current_height"`
	Total         BalanceItem `json:"total"`      // Total staked amount in satoshis
	Redeemable    BalanceItem `json:"redeemable"` // Amount that can be redeemed in satoshis
	Redeemed      BalanceItem `json:"redeemed"`   // Amount that has been redeemed in satoshis
	Locked        BalanceItem `json:"locked"`     // Amount that is still locked in satoshis
	Burned        BalanceItem `json:"burned"`
}

const (
	CreateStakePath    = "/v1/stakes/create"
	UpdateStakeFeePath = "/v1/stakes/update_fee"
	RedeemStakePath    = "/v1/stakes/redeem"
	ListStakePath      = "/v1/stakes/list"
	StakeBalancePath   = "/v1/stakes/balance"
)

type StakeInterface interface {
	CreateStake(ctx context.Context, req *CreateStakeReq) (*CreateStakeAck, error)
	UpdateStakeFee(ctx context.Context, req *UpdateStakeFeeReq) (*UpdateStakeFeeAck, error)
	RedeemStake(ctx context.Context, req *RedeemStakeReq) (*RedeemStakeAck, error)
	ListStake(ctx context.Context, req *ListStakeReq) (*ListStakeAck, error)
	StakeBalance(ctx context.Context, req *StakeBalanceReq) (*StakeBalanceAck, error)
}
