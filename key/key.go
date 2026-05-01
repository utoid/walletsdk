package key

import "errors"
import "github.com/utoid/go-utocoin/encoding/base58"
import "github.com/utoid/btcd/btcec"

type PrivateKey struct {
	p *btcec.PrivateKey
}

func NewPrivateKeyFromString(s string) (*PrivateKey, error) {
	b, err := base58.DecodeString(s)
	if err != nil {
		return nil, errors.New("invalid private key: " + err.Error())
	}
	if len(b) != btcec.PrivKeyBytesLen {
		return nil, errors.New("invalid private key length: expected 32 bytes")
	}
	privKey, _ := btcec.PrivKeyFromBytes(b)
	return &PrivateKey{p: privKey}, nil
}

func NewPrivateKey() (*PrivateKey, error) {
	p, err := btcec.NewPrivateKey()
	if err != nil {
		return nil, err
	}
	return &PrivateKey{p: p}, nil
}

func (k *PrivateKey) Export() *btcec.PrivateKey {
	return k.p
}

func (k *PrivateKey) EncodeToString() string {
	return base58.EncodeToString(k.p.Serialize())
}
