package client

import (
	"context"
	"net/http"

	"github.com/utoid/walletsdk/types"
)

type TxPayer interface {
	UpdateTxAmount(ctx context.Context, req *types.UpdateAmountReq) (*types.UpdateTxAck, error)
	CreateTx(ctx context.Context, req *types.CreateTxReq) (tx *types.CreateTxAck, err error)

	CreateCheque(ctx context.Context, req *types.CreateChequeReq) (ack *types.CreateChequeAck, err error)
	SelectCheque(ctx context.Context, req *types.SelectChequeReq) (ack *types.SelectChequeAck, err error)

	CreateStake(ctx context.Context, req *types.CreateStakeReq) (ack *types.CreateStakeAck, err error)
	ListStake(ctx context.Context, req *types.ListStakeReq) (ack *types.ListStakeAck, err error)
	RedeemStake(ctx context.Context, req *types.RedeemStakeReq) (ack *types.RedeemStakeAck, err error)
	StakeBalance(ctx context.Context, req *types.StakeBalanceReq) (ack *types.StakeBalanceAck, err error)
	TxCommon
}

type TxPayee interface {
	UpdateTxAmountExpect(ctx context.Context, req *types.UpdateAmountReq) (*types.UpdateTxAck, error)
	CommitTx(ctx context.Context, req *types.CommitTxReq) (*types.CommitTxAck, error)
	BurnTx(ctx context.Context, req *types.BurnTxReq) (*types.BurnTxAck, error)
	ConfirmTx(ctx context.Context, req *types.ConfirmTxReq) (*types.ConfirmTxAck, error)
	UpdateTxFee(ctx context.Context, req *types.UpdateFeeReq) (*types.UpdateFeeAck, error)
	TxCommon
}

type TxCommon interface {
	GetPayeeAddress(ctx context.Context, req *types.GetPayeeAddressReq) (*types.GetPayeeAddressAck, error)
	GetKeyAddress(ctx context.Context, req *types.GetKeyAddressReq) (*types.GetKeyAddressAck, error)
	GetWalletReceiveAddress(ctx context.Context, req *types.GetWalletReceiveAddressReq) (*types.GetWalletReceiveAddressAck, error)
	SwitchKey(ctx context.Context, req *types.SwitchKeyReq) (*types.SwitchKeyAck, error)

	ListCheque(ctx context.Context, req *types.ListChequeReq) (ack *types.ListChequeAck, err error)
	ListCoins(ctx context.Context, req *types.ListCoinsReq) (ack *types.ListCoinsAck, err error)
	ImportCoin(ctx context.Context, req *types.ImportCoinReq) (ack *types.ImportCoinAck, err error)
	ChequeToCheque(ctx context.Context, req *types.ChequeToChequeReq) (*types.ChequeToChequeAck, error)
	ChequeBalance(ctx context.Context, req *types.ChequeBalanceReq) (ack *types.ChequeBalanceAck, err error)

	Get(ctx context.Context, id string) (tx *types.TxData, err error)
	GetTx(ctx context.Context, req *types.GetTxReq) (tx *types.GetTxAck, err error)
	ListTx(ctx context.Context, req *types.ListTxReq) (txs *types.ListTxAck, err error)
	ValidateTx(ctx context.Context, req *types.ValidateTxReq) (*types.ValidateTxAck, error)
	CashCheque(ctx context.Context, req *types.CashChequeReq) (*types.CashChequeAck, error)

	types.ContactInterface
	types.ChatInterface
	types.PendingInterface
	types.StatusInterface
}

// ensure _Client implements the API interfaces
var _ types.Api = (*_Client)(nil)

func NewPayee(transport http.RoundTripper, opts ...Option) (TxPayee, error) {
	return newClient(Payee, transport, opts...)
}

func NewPayer(transport http.RoundTripper, opts ...Option) (TxPayer, error) {
	return newClient(Payer, transport, opts...)
}

func newClient(tag int, transport http.RoundTripper, opts ...Option) (*_Client, error) {
	c := &_Client{
		tag: tag,
	}
	cli, err := NewBasicClient(transport, opts...)
	if err != nil {
		return nil, err
	}
	c.BasicClient = cli
	return c, nil
}

const (
	Payee = 1
	Payer = 2
	Sync  = 3
)

type _Client struct {
	*BasicClient
	tag int
}

func (c *_Client) GetPayeeAddress(ctx context.Context, req *types.GetPayeeAddressReq) (*types.GetPayeeAddressAck, error) {
	resp := &types.GetPayeeAddressAck{}
	if err := c.Call(ctx, types.GetPayeeAddressPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) GetKeyAddress(ctx context.Context, req *types.GetKeyAddressReq) (*types.GetKeyAddressAck, error) {
	resp := &types.GetKeyAddressAck{}
	if err := c.Call(ctx, types.GetKeyAddressPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) GetWalletReceiveAddress(ctx context.Context, req *types.GetWalletReceiveAddressReq) (*types.GetWalletReceiveAddressAck, error) {
	resp := &types.GetWalletReceiveAddressAck{}
	if err := c.Call(ctx, types.GetWalletReceiveAddressPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) SwitchKey(ctx context.Context, req *types.SwitchKeyReq) (*types.SwitchKeyAck, error) {
	resp := &types.SwitchKeyAck{}
	if err := c.Call(ctx, types.SwitchKeyPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) ValidateTx(ctx context.Context, req *types.ValidateTxReq) (*types.ValidateTxAck, error) {
	resp := &types.ValidateTxAck{}
	if err := c.Call(ctx, types.ValidateTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) CreateTx(ctx context.Context, req *types.CreateTxReq) (tx *types.CreateTxAck, err error) {
	resp := &types.CreateTxAck{}
	if err = c.Call(ctx, types.CreateTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) Get(ctx context.Context, id string) (tx *types.TxData, err error) {
	r, err := c.GetTx(ctx, &types.GetTxReq{
		ID: id,
	})
	if err != nil {
		return nil, err
	}
	return &r.Tx, nil
}

func (c *_Client) GetTx(ctx context.Context, req *types.GetTxReq) (tx *types.GetTxAck, err error) {
	resp := &types.GetTxAck{}
	if err = c.Call(ctx, types.GetTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) ListTx(ctx context.Context, req *types.ListTxReq) (txs *types.ListTxAck, err error) {
	resp := &types.ListTxAck{}
	if err = c.Call(ctx, types.ListTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) CommitTx(ctx context.Context, req *types.CommitTxReq) (*types.CommitTxAck, error) {
	resp := &types.CommitTxAck{}
	if err := c.Call(ctx, types.CommitTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) BurnTx(ctx context.Context, req *types.BurnTxReq) (*types.BurnTxAck, error) {
	resp := &types.BurnTxAck{}
	if err := c.Call(ctx, types.BurnTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) ConfirmTx(ctx context.Context, req *types.ConfirmTxReq) (*types.ConfirmTxAck, error) {
	resp := &types.ConfirmTxAck{}
	if err := c.Call(ctx, types.ConfirmTxPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) UpdateTxAmount(ctx context.Context, req *types.UpdateAmountReq) (*types.UpdateTxAck, error) {
	resp := &types.UpdateTxAck{}
	if err := c.Call(ctx, types.UpdateAmountPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) UpdateTxAmountExpect(ctx context.Context, req *types.UpdateAmountReq) (*types.UpdateTxAck, error) {
	resp := &types.UpdateTxAck{}
	if err := c.Call(ctx, types.UpdateAmountExpectPath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) UpdateTxFee(ctx context.Context, req *types.UpdateFeeReq) (*types.UpdateFeeAck, error) {
	resp := &types.UpdateFeeAck{}
	if err := c.Call(ctx, types.UpdateFeePath, req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *_Client) CreateCheque(ctx context.Context, req *types.CreateChequeReq) (ack *types.CreateChequeAck, err error) {
	ack = &types.CreateChequeAck{}
	if err = c.Call(ctx, types.CreateChequePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ImportCoin(ctx context.Context, req *types.ImportCoinReq) (ack *types.ImportCoinAck, err error) {
	ack = &types.ImportCoinAck{}
	if err = c.Call(ctx, types.ImportCoinPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ListCheque(ctx context.Context, req *types.ListChequeReq) (ack *types.ListChequeAck, err error) {
	ack = &types.ListChequeAck{}
	if err = c.Call(ctx, types.ListChequePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ListCoins(ctx context.Context, req *types.ListCoinsReq) (ack *types.ListCoinsAck, err error) {
	ack = &types.ListCoinsAck{}
	if err = c.Call(ctx, types.ListCoinsPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) SelectCheque(ctx context.Context, req *types.SelectChequeReq) (ack *types.SelectChequeAck, err error) {
	ack = &types.SelectChequeAck{}
	if err = c.Call(ctx, types.SelectChequePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ChequeBalance(ctx context.Context, req *types.ChequeBalanceReq) (ack *types.ChequeBalanceAck, err error) {
	ack = &types.ChequeBalanceAck{}
	if err = c.Call(ctx, types.ChequeBalancePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) CashCheque(ctx context.Context, req *types.CashChequeReq) (*types.CashChequeAck, error) {
	ack := &types.CashChequeAck{}
	if err := c.Call(ctx, types.CashChequePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ChequeToCheque(ctx context.Context, req *types.ChequeToChequeReq) (*types.ChequeToChequeAck, error) {
	ack := &types.ChequeToChequeAck{}
	if err := c.Call(ctx, types.Cheque2ChequePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) CreateStake(ctx context.Context, req *types.CreateStakeReq) (ack *types.CreateStakeAck, err error) {
	ack = &types.CreateStakeAck{}
	if err = c.Call(ctx, types.CreateStakePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) UpdateStakeFee(ctx context.Context, req *types.UpdateStakeFeeReq) (ack *types.UpdateStakeFeeAck, err error) {
	ack = &types.UpdateStakeFeeAck{}
	if err = c.Call(ctx, types.CreateStakePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ListStake(ctx context.Context, req *types.ListStakeReq) (ack *types.ListStakeAck, err error) {
	ack = &types.ListStakeAck{}
	if err = c.Call(ctx, types.ListStakePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) RedeemStake(ctx context.Context, req *types.RedeemStakeReq) (ack *types.RedeemStakeAck, err error) {
	ack = &types.RedeemStakeAck{}
	if err = c.Call(ctx, types.RedeemStakePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) StakeBalance(ctx context.Context, req *types.StakeBalanceReq) (ack *types.StakeBalanceAck, err error) {
	ack = &types.StakeBalanceAck{}
	if err = c.Call(ctx, types.StakeBalancePath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) CreateContact(ctx context.Context, req *types.CreateContactReq) (ack *types.CreateContactAck, err error) {
	ack = &types.CreateContactAck{}
	if err = c.Call(ctx, types.CreateContactPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ListContacts(ctx context.Context, req *types.ListContactsReq) (ack *types.ListContactsAck, err error) {
	ack = &types.ListContactsAck{}
	if err = c.Call(ctx, types.ListContactsPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) DeleteContact(ctx context.Context, req *types.DeleteContactReq) (ack *types.DeleteContactAck, err error) {
	ack = &types.DeleteContactAck{}
	if err = c.Call(ctx, types.DeleteContactPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) SendChat(ctx context.Context, req *types.SendChatReq) (*types.SendChatAck, error) {
	ack := &types.SendChatAck{}
	if err := c.Call(ctx, types.SendChatPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ListChat(ctx context.Context, req *types.ListChatReq) (*types.ListChatAck, error) {
	ack := &types.ListChatAck{}
	if err := c.Call(ctx, types.ListChatPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) SyncChat(ctx context.Context, req *types.ChatSyncRequest) (*types.ChatSyncAck, error) {
	ack := &types.ChatSyncAck{}
	if err := c.Call(ctx, types.SyncChatToPeer, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) ListPending(ctx context.Context, req *types.ListPendingReq) (*types.ListPendingAck, error) {
	ack := &types.ListPendingAck{}
	if err := c.Call(ctx, types.ListPendingPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}

func (c *_Client) Status(ctx context.Context, req *types.StatusReq) (*types.StatusAck, error) {
	ack := &types.StatusAck{}
	if err := c.Call(ctx, types.StatusPath, req, ack); err != nil {
		return nil, err
	}
	return ack, nil
}
