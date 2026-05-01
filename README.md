# walletsdk

UTOWallet SDK - Go client library for UTOCoin wallet operations.

## Overview

This SDK provides a clean, type-safe client interface for interacting with UTOCoin wallet services. It supports:

- **Payer operations**: Create transactions, manage cheques and stakes
- **Payee operations**: Commit, burn, and validate transactions
- **Peer-to-peer sync**: Synchronize transactions and chat messages between wallets
- **Chain operations**: Interact with the UTOCoin blockchain

## Installation

```bash
go get github.com/utoid/walletsdk
```

## Quick Start

### Payer Client

```go
package main

import (
    "context"
    "log"
    "net/http"

    "github.com/utoid/walletsdk/client"
    "github.com/utoid/walletsdk/types"
)

func main() {
    // Create a payer client
    transport := &http.Transport{}
    payer, err := client.NewPayer(transport,
        client.WithTransportPrivateKey("your-private-key"),
        client.WithDebug(true),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Create a transaction
    tx, err := payer.CreateTx(context.Background(), &types.CreateTxReq{
        Payee:   "payee-address",
        Amount:  1000000,
        Fees:    1000,
        Private: true,
    })
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Transaction created: %s", tx.Tx.ID)
}
```

### Payee Client

```go
// Create a payee client
payee, err := client.NewPayee(transport,
    client.WithTransportPrivateKey("your-private-key"),
)

// Commit a transaction
ack, err := payee.CommitTx(context.Background(), &types.CommitTxReq{
    ID: "transaction-id",
})
```

### Peer Sync Client

```go
// Create a peer client for P2P synchronization
peer, err := client.NewPeerClient(transport,
    client.WithTransportPrivateKey("your-private-key"),
)

// Sync transactions with a peer
syncAck, err := peer.Sync(&types.SyncRequest{
    ToPayer: []types.SyncToPayerPayload{...},
    ToPayee: []types.SyncToPayeePayload{...},
    Created: []types.TxData{...},
})
```

## Client Options

All client constructors accept the following options:

- `WithDebug(bool)` - Enable debug logging
- `WithLogger(*slog.Logger)` - Set custom logger
- `WithTimeout(time.Duration)` - Set request timeout (default: 45s)
- `WithTransportPrivateKey(string)` - Set private key for signing requests

## Package Structure

```
github.com/utoid/walletsdk
├── types/       # API type definitions (requests, responses, interfaces)
├── client/      # HTTP client implementations
├── id/          # Unique ID generation utilities
```

## API Types

The `types` package contains all request/response structures and interface definitions:

- `CreateTxReq`, `CreateTxAck` - Transaction creation
- `CommitTxReq`, `CommitTxAck` - Transaction commitment
- `CreateChequeReq`, `CreateChequeAck` - Cheque management
- `CreateStakeReq`, `CreateStakeAck` - Stake operations
- `SendChatReq`, `SendChatAck` - Chat messaging
- And more...

See the [types package documentation](./types) for complete API reference.

## Requirements

- Go 1.24+
- UTOCoin wallet service (walletd) running and accessible

## License

[Your License Here]
