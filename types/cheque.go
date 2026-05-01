package types

import "context"

type CreateChequeReq struct {
	Amount uint64 `json:"amount"` // Amount to stake in satoshis
}

type CreateChequeAck struct {
	Id   string `json:"id"` // Unique identifier for the cheque
	Hash string `json:"hash"`
}

type ListChequeReq struct {
	// time format RFC3339
	CreateAfter    string `json:"create_after,omitempty"`
	CreateBefore   string `json:"create_before,omitempty"`
	InUse          *bool  `json:"in_use,omitempty"`
	IncludePending bool   `json:"include_pending,omitempty"`
	// filter by amount, more than or equal
	Amount uint64 `json:"amount"`
}

type ChequeData struct {
	ID       string `json:"id"`     // Unique identifier for the cheque
	Amount   uint64 `json:"amount"` // Amount of the cheque in satoshis
	InUse    bool   `json:"in_use"` // Indicates if the cheque is currently in use
	OutPoint string `json:"out_point"`
	SourceId string `json:"source_id,omitempty"`
	State    int    `json:"state,omitempty"`
	Height   uint64 `json:"height"`
	UsedAt   int64  `json:"used_at"`
}

type ListChequeAck struct {
	Cheques []ChequeData `json:"cheques"` // List of cheques
}

type SelectChequeReq struct {
	LimitAmount uint64 `json:"amount"` // Amount to select in satoshis
	//largest random minimize(Change) prefer(Confirmed), default is largest
	Strategy string `json:"strategy,omitempty"`
}

type SelectChequeAck struct {
	Cheques []ChequeData `json:"cheques"` // List of selected cheques
}

type ChequeBalanceReq struct {
	// no fields
}

type ChequeBalanceAck struct {
	Total     BalanceItem `json:"total"` // Total staked amount in satoshis
	InUse     BalanceItem `json:"in_use"`
	Available BalanceItem `json:"available"` // Amount that can be used in satoshis
}

type CashChequeReq struct {
	ID      string `json:"id"`
	Fee     uint64 `json:"fee"`
	Force   bool   `json:"force"`
	Address string `json:"address"`
}

type CashChequeAck struct {
	Hash string `json:"hash"`
}

type ChequeToChequeReq struct {
	ChequeIds []string `json:"cheque_ids"`
	Fees      uint64   `json:"fees"`
	Force     bool     `json:"force"`
	Amount    uint64   `json:"amount,omitempty"`  //0 means all
	Address   string   `json:"address,omitempty"` // empty means self
}

type ChequeToChequeAck struct {
	Hash string `json:"hash"`
}

const (
	CreateChequePath  = "/v1/cheques/create"
	ListChequePath    = "/v1/cheques/list"
	SelectChequePath  = "/v1/cheques/select"
	ChequeBalancePath = "/v1/cheques/balance"
	CashChequePath    = "/v1/cheques/cash"
	Cheque2ChequePath = "/v1/cheques/cheque2cheque"
)

type ChequeInterface interface {
	CreateCheque(ctx context.Context, req *CreateChequeReq) (*CreateChequeAck, error)
	ListCheque(ctx context.Context, req *ListChequeReq) (*ListChequeAck, error)
	SelectCheque(ctx context.Context, req *SelectChequeReq) (*SelectChequeAck, error)
	ChequeBalance(ctx context.Context, req *ChequeBalanceReq) (*ChequeBalanceAck, error)
	CashCheque(ctx context.Context, req *CashChequeReq) (*CashChequeAck, error)
	ChequeToCheque(ctx context.Context, req *ChequeToChequeReq) (*ChequeToChequeAck, error)
}
