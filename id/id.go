package id

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"
)

type ID [12]byte

var NilID ID
var ErrInvalidIDHex = errors.New("the provided hex string is not a valid hex ID")

var idCounter = randUint32()
var uniqueIndex = randBytes()

func randBytes() [4]byte {
	var b [4]byte
	_, err := io.ReadFull(rand.Reader, b[:])
	if err != nil {
		panic(fmt.Errorf("cannot initialize id with crypto.rand.Reader: %w", err))
	}
	return b
}

func randUint32() uint32 {
	b := randBytes()
	return binary.BigEndian.Uint32(b[:4])
}

func putUint24(b []byte, v uint32) {
	b[0] = byte(v >> 16)
	b[1] = byte(v >> 8)
	b[2] = byte(v)
}

func NewIdFromTimestamp(timestamp time.Time, category byte) ID {
	var b [12]byte
	binary.BigEndian.PutUint32(b[0:4], uint32(timestamp.Unix()))
	copy(b[4:8], uniqueIndex[:])
	putUint24(b[8:11], atomic.AddUint32(&idCounter, 1))
	b[11] = category
	return b
}

func (id ID) Timestamp() time.Time {
	unixSecs := binary.BigEndian.Uint32(id[0:4])
	return time.Unix(int64(unixSecs), 0).UTC()
}

func (id ID) String() string {
	return hex.EncodeToString(id[:])
}

func (id ID) Category() byte {
	return id[11]
}

func IDFromString(s string) (ID, error) {
	if len(s) != 24 {
		return NilID, ErrInvalidIDHex
	}

	var oid [12]byte
	_, err := hex.Decode(oid[:], []byte(s))
	if err != nil {
		return NilID, err
	}

	return oid, nil
}
