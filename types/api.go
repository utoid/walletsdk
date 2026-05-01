package types

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Api interface {
	TxInterface
	ChequeInterface
	CoinInterface
	StakeInterface
	KeyInterface
	ContactInterface
	ChatInterface
	PendingInterface
	StatusInterface
}

const (
	SignHeader  = "X-Wallet-Sign"
	FromHeader  = "X-Wallet-Payer"
	ReqIdHeader = "X-Wallet-ReqId"
)

const (
	WalletDomain = "wallet.utocoin"
)

var (
	ErrInvalidBody      = errors.New("invalid body")
	ErrTxNotOwned       = errors.New("tx not owned")
	ErrInvalidTx        = errors.New("invalid tx")
	ErrTxNotFound       = errors.New("tx not found")
	ErrStakeNotFound    = errors.New("stake not found")
	ErrChequeNotFound   = errors.New("cheque not found")
	ErrChequeUsed       = errors.New("cheque already used")
	ErrInvalidA7        = errors.New("invalid a7")
	ErrInvalidSigned    = errors.New("invalid signed")
	ErrPermissionDenied = errors.New("permission denied")
)

type ServerSideError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s ServerSideError) Error() string {
	return fmt.Sprintf("%d: %s", s.Code, s.Message)
}

type Response struct {
	Result json.RawMessage  `json:"result,omitempty"`
	Error  *ServerSideError `json:"error,omitempty"`
}

// cheque source
const (
	SourceUnknown = iota
	SourceCash
	SourceCheque
	SourceTxCommit
	SourceTxCommitChange
	SourceStakeChange
	SourceStakeRedeem
	SourceStakeBurn
	SourceChequeToCheque
)

const (
	StateInit = iota
	StateSubmitting
	StateOnline
	StateRollback
	StakeUpdateFeeSubmitting
)

const (
	ChequeIDType = 1 + iota
	StakeIDType
	TxIDType
	KeyIDType
	ContactIDType
	PendingTxIDType
	SyncItemIDType
	ChatIDType
	ReqIDType = 255
)
