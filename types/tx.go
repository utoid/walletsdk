package types

import (
	"context"
	"encoding/json"
	"net/http"
)

type CreateTxReq struct {
	Id        string   `json:"id"`
	Payer     string   `json:"payer"`
	Payee     string   `json:"payee"`
	PayeeAddr string   `json:"payee_addr"` // payee address, used for cheque
	Message   string   `json:"message"`
	Fees      uint64   `json:"fees"`
	MinFees   uint64   `json:"min_fees"`
	MaxFees   uint64   `json:"max_fees"`
	Stake     string   `json:"stake_id,omitempty"`
	Cheques   []string `json:"cheque_ids,omitempty"`
	//if not specified stake and cheque, will use this amount to select cheque and stake more than amount+fees
	LimitAmount uint64         `json:"limit_amount"`
	SyncPayer   *TransProtocol `json:"sync_payer,omitempty"`
	SyncPayee   *TransProtocol `json:"sync_payee,omitempty"`
}

type CreateTxAck struct {
	Tx TxData `json:"tx"`
}

type CommitTxReq struct {
	ID   string         `json:"id"`
	Sync *TransProtocol `json:"sync,omitempty"` // sync protocol, used for syncing tx data
}

type CommitTxAck struct {
	Hash string `json:"hash"`
}

type BurnTxReq struct {
	ID      string         `json:"id"`
	SpentTx string         `json:"spent_tx"`
	Sync    *TransProtocol `json:"sync,omitempty"` // sync protocol, used for syncing tx data
}

type BurnTxAck struct {
	BurnHash string `json:"burn_hash"`
	SpentTx  string `json:"spent_hash"`
}

type ConfirmTxReq struct {
	ID string `json:"id"`
}

type ConfirmTxAck struct {
	CommitConfirms int64 `json:"commit_confirms"` // number of confirms required for the tx to be committed
	BurnConfirms   int64 `json:"burn_confirms"`   // number of confirms required for the tx to be burned
}

type GetTxReq struct {
	ID   string         `json:"id"`
	Sync *TransProtocol `json:"sync,omitempty"` // sync protocol, used for syncing tx data
}

type TxData struct {
	ID string `json:"id"`

	SyncPayer json.RawMessage `json:"sync_payer,omitempty"`
	SyncPayee json.RawMessage `json:"sync_payee,omitempty"`

	Amount       uint64 `json:"amount"`
	SignedCheque string `json:"signed_cheque"`
	PayerVersion uint64 `json:"payer_version"`

	AmountExpect uint64 `json:"amount_expect"`
	PayeeVersion uint64 `json:"payee_version"`

	Payer         string          `json:"payer"`
	Payee         string          `json:"payee"`
	Promise       json.RawMessage `json:"promise"`
	Cheque        string          `json:"cheque"`
	ChequeAmount  uint64          `json:"cheque_amount"`
	Message       string          `json:"message"`
	Fees          uint64          `json:"fees"`
	StakingAmount uint64          `json:"staking_amount"`
	StakingUTXO   string          `json:"staking_utxo"`
	CommitHash    string          `json:"commit_hash"`
	PayeeAddr     string          `json:"payee_addr"` // payee address, used for cheque
	PayeeError    string          `json:"payee_error"`

	Freeze bool `json:"freeze"`
	Commit int  `json:"commit"`

	ChequeId string `json:"cheque_id,omitempty"` // cheque id, used for cheque
	StakeId  string `json:"stake_id,omitempty"`  // stake id, used for stake

	CreateAt int64 `json:"create_at"`
	FreezeAt int64 `json:"freeze_at"`
	CommitAt int64 `json:"commit_at"`

	MaxFees uint64 `json:"max_fees"`
	MinFees uint64 `json:"min_fees"`
}

type GetTxAck struct {
	Tx TxData `json:"tx"`
}

type ListTxReq struct {
	Payer string `json:"payer,omitempty"`
	Payee string `json:"payee,omitempty"`
	// time format RFC3339
	CreateAfter  string `json:"create_after,omitempty"`
	CreateBefore string `json:"create_before,omitempty"`
	CommitAfter  string `json:"commit_after,omitempty"`
	CommitBefore string `json:"commit_before,omitempty"`
}

type ListTxAck struct {
	Txs []TxData `json:"txs"`
}

type Point struct {
	Sequence int
	Value    uint64
}

type TransProtocol struct {
	Protocol string `json:"protocol"`
	A7       string `json:"a7"`
	Endpoint string `json:"endpoint"`
}

func (t *TransProtocol) ToMap() map[string]any {
	fields := make(map[string]any)
	fields["a7"] = t.A7
	fields["endpoint"] = t.Endpoint
	return fields
}

type UpdateAmountReq struct {
	ID           string         `json:"id"`
	Amount       int64          `json:"amount"`
	SyncProtocol *TransProtocol `json:"sync,omitempty"`
}

type UpdateTxAck struct {
}

type SyncRequest struct {
	ToPayer []SyncToPayerPayload `json:"to_payer"`
	ToPayee []SyncToPayeePayload `json:"to_payee"`
	Created []TxData             `json:"created"` //to payee
}

type SyncToPayerPayload struct {
	TxID         string `json:"id"`
	Payer        string `json:"payer"`
	Payee        string `json:"payee"`
	AmountExpect uint64 `json:"amount_expect"`
	Fees         uint64 `json:"fees"`
	PayeeVersion uint64 `json:"payee_version"`
	CommitHash   string `json:"commit_hash"`
	CommitAt     int64  `json:"commit_at"`
	CommitStatus int    `json:"commit"`
	PayeeError   string `json:"payee_error"`
	SpentTx      string `json:"spent_tx"`
	BurnHash     string `json:"burn_hash"`
	Burned       bool   `json:"burned"`
	BurnedAt     int64  `json:"burned_at"`
}

type SyncToPayeePayload struct {
	TxID         string `json:"id"`
	Payer        string `json:"payer"`
	Payee        string `json:"payee"`
	SignedCheque string `json:"signed_cheque"`
	Amount       uint64 `json:"amount"`
	PayerVersion uint64 `json:"payer_version"`
}

type SyncAck struct {
	FailedTx []string `json:"failed"`
}

type ValidateTxReq struct {
	ID          string `json:"id"`
	MinLockTime int64  `json:"min_lock_time,omitempty"` // minimum lock time for the tx
	Confirms    int64  `json:"confirms,omitempty"`      // number of confirms required for the tx
}

type ValidateTxAck struct {
	CommitHash string `json:"commit_hash,omitempty"`
	BurnHash   string `json:"burn_hash,omitempty"`
}

type UpdateFeeReq struct {
	ID   string         `json:"id"`
	Fees uint64         `json:"fees"`
	Sync *TransProtocol `json:"sync,omitempty"`
}

type UpdateFeeAck struct {
}

const (
	CreateTxPath           = "/v1/transactions/create"
	CommitTxPath           = "/v1/transactions/commit"
	BurnTxPath             = "/v1/transactions/burn"
	GetTxPath              = "/v1/transactions/get"
	ListTxPath             = "/v1/transactions/list"
	UpdateAmountPath       = "/v1/transactions/update_amount"
	UpdateAmountExpectPath = "/v1/transactions/update_amount_expect"
	UpdateFeePath          = "/v1/transactions/update_fee"
	ValidateTxPath         = "/v1/transactions/validate"
	ConfirmTxPath          = "/v1/transactions/confirm"

	ProxyPath   = "/v1/wallet/delegate/"
	HDProxyPath = "/v1/wallet/hd/"
)

type TxInterface interface {
	CreateTx(ctx context.Context, req *CreateTxReq) (*CreateTxAck, error)
	CommitTx(ctx context.Context, req *CommitTxReq) (*CommitTxAck, error)
	BurnTx(ctx context.Context, req *BurnTxReq) (*BurnTxAck, error)
	ConfirmTx(ctx context.Context, req *ConfirmTxReq) (*ConfirmTxAck, error)
	GetTx(ctx context.Context, req *GetTxReq) (*GetTxAck, error)
	ListTx(ctx context.Context, req *ListTxReq) (*ListTxAck, error)
	ValidateTx(ctx context.Context, req *ValidateTxReq) (*ValidateTxAck, error)
	UpdateTxAmount(ctx context.Context, req *UpdateAmountReq) (*UpdateTxAck, error)
	UpdateTxAmountExpect(ctx context.Context, req *UpdateAmountReq) (*UpdateTxAck, error)
	UpdateTxFee(ctx context.Context, req *UpdateFeeReq) (*UpdateFeeAck, error)
}

const (
	SyncTxToPeer = "/v1/transactions/sync_peer"
)

type PeerReq struct {
	A7       string `json:"a7"`
	Endpoint string `json:"endpoint"`
	Server   bool   `json:"server"`
}

type PeerAck struct {
}

type ProtocolFactory interface {
	Transport(options map[string]any) (http.RoundTripper, error)
}
