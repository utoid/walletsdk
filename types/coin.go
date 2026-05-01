package types

import "context"

type ListCoinsReq struct{}

type CoinData struct {
	ID              string `json:"id"`
	Outpoint        string `json:"outpoint"`
	TxID            string `json:"txid"`
	Vout            uint32 `json:"vout"`
	Address         string `json:"address"`
	ScriptPubKey    string `json:"script_pub_key"`
	Amount          uint64 `json:"amount"`
	Confirmations   int64  `json:"confirmations"`
	Spendable       bool   `json:"spendable"`
	Solvable        bool   `json:"solvable"`
	Safe            bool   `json:"safe"`
	DiscoverySource string `json:"discovery_source"`
}

type ListCoinsAck struct {
	Coins []CoinData `json:"coins"`
}

type ImportCoinReq struct {
	Outpoint  string   `json:"outpoint,omitempty"`
	Outpoints []string `json:"outpoints,omitempty"`
}

type ImportCoinAck struct {
	Id        string   `json:"id"`
	Hash      string   `json:"hash"`
	Outpoint  string   `json:"outpoint,omitempty"`
	Outpoints []string `json:"outpoints,omitempty"`
	Amount    uint64   `json:"amount"`
}

const (
	ListCoinsPath  = "/v1/coins/list"
	ImportCoinPath = "/v1/coins/import"
)

type CoinInterface interface {
	ListCoins(ctx context.Context, req *ListCoinsReq) (*ListCoinsAck, error)
	ImportCoin(ctx context.Context, req *ImportCoinReq) (*ImportCoinAck, error)
}
