package types

import "context"

type GetPayeeAddressReq struct {
}

type GetPayeeAddressAck struct {
	Address string `json:"address"`
}

type GetKeyAddressReq struct {
}

type GetKeyAddressAck struct {
	Address string `json:"address"`
}

type GetWalletReceiveAddressReq struct {
}

type GetWalletReceiveAddressAck struct {
	Address string `json:"address"`
}

type KeyInterface interface {
	GetPayeeAddress(ctx context.Context, req *GetPayeeAddressReq) (*GetPayeeAddressAck, error)
	GetKeyAddress(ctx context.Context, req *GetKeyAddressReq) (*GetKeyAddressAck, error)
	GetWalletReceiveAddress(ctx context.Context, req *GetWalletReceiveAddressReq) (*GetWalletReceiveAddressAck, error)
	SwitchKey(ctx context.Context, req *SwitchKeyReq) (*SwitchKeyAck, error)
}

const (
	GetPayeeAddressPath         = "/v1/key/payee_address"
	GetKeyAddressPath           = "/v1/key/address"
	GetWalletReceiveAddressPath = "/v1/key/receive_address"
	SwitchKeyPath               = "/v1/key/switch"
)

type SwitchKeyReq struct {
	OldPayeeAddress string `json:"old_address"`
	Reason          string `json:"reason"`
}

type SwitchKeyAck struct {
	NewPayeeAddress string `json:"new_address"`
}
