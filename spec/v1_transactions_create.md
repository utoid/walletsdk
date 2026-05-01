# /v1/transactions/create

Create a bilateral payment transaction between a payer and payee.  The payer
locks stake and cheque proofs, producing a promise that the payee can later
verify and commit on-chain.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/create`
- **Content-Type:** `application/json`
- **Authentication:** Every request must be signed with the caller's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58 string). Used to derive the public key for signature verification. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the exact JSON payload. |
| `X-Wallet-ReqId` | No | Client-generated identifier for idempotence or tracing. |

Requests without valid signatures are rejected with `400 Bad Request` and
`ErrInvalidSigned`.

## Request

### Example

```json
{
  "id": "tx_20251120_0001",
  "payer": "A7PAYER1234567890",
  "payee": "A7PAYEE0987654321",
  "payee_addr": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqp0u8n",
  "message": "Invoice #42",
  "fees": 300,
  "min_fees": 200,
  "max_fees": 500,
  "stake": "stake_8f9ac5b2",
  "cheque_ids": ["cq_01f8zvb1", "cq_01f8zvb2"],
  "limit_amount": 75000,
  "sync_payer": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  },
  "sync_payee": {
    "protocol": "http",
    "a7": "A7PAYEE0987654321",
    "endpoint": "https://payee.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.CreateTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Caller-chosen transaction ID. Must be globally unique; CLI uses `id.NewIdFromTimestamp`. |
| `payer` | `string` | Yes | Payer A7 address (usually matches `X-Wallet-Payer`). |
| `payee` | `string` | Yes | Payee A7 address. Retrieved from the contact record. |
| `payee_addr` | `string` | Yes | Payee cheque address (Taproot script). |
| `message` | `string` | No | Free-form UTF-8 message included with the transaction. |
| `fees` | `uint64` | Yes | Target fee in satoshis the payer is willing to cover. |
| `min_fees` | `uint64` | No | Lower bound for dynamic fee adjustment (satoshis). |
| `max_fees` | `uint64` | No | Upper bound for dynamic fee adjustment (satoshis). |
| `stake` | `string` | No | Stake ID to consume. If empty, wallet selects one automatically. |
| `cheque_ids` | `string[]` | No | Specific cheque IDs to spend. When omitted wallet selects suitable cheques. |
| `limit_amount` | `uint64` | Yes | Total amount (satoshis) the payer intends to send. Used for cheque and stake selection. |
| `sync_payer` | [`TransProtocol`](#transprotocol) | No | Payer transport descriptor for downstream sync. |
| `sync_payee` | [`TransProtocol`](#transprotocol) | No | Payee transport descriptor, usually provided when the contact shares a wallet endpoint. |

### `TransProtocol`

```json
{
  "protocol": "http",
  "a7": "A7...",
  "endpoint": "https://wallet.example.com"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `protocol` | `string` | Yes | Transport key. Built-in options: `http`, `https`, `ipv7`. |
| `a7` | `string` | Yes | Remote wallet A7 identity. |
| `endpoint` | `string` | Yes | Fully qualified URL or ipv7 endpoint understood by the chosen protocol. |

## Response

### Example

On success (`200 OK`) the server returns:

```json
{
  "result": {
    "tx": {
      "id": "...",
      "payer": "...",
      "payee": "...",
      "amount": 0,
      "fees": 300,
      "sync_payer": {"protocol": "http", "a7": "...", "endpoint": "..."},
      "sync_payee": {"protocol": "http", "a7": "...", "endpoint": "..."},
      "promise": "...",
      "staking_utxo": "...",
      "cheque": "...",
      "create_at": 1732046400
    }
  }
}
```

### Schema

`api.CreateTxAck` embeds a `tx` field with `api.TxData`:

| Field | Type | Description |
|-------|------|-------------|
| `tx.id` | `string` | Transaction identifier (echoes request `id`). |
| `tx.amount` | `uint64` | Amount already acknowledged by the payer. Initially `0` until the payee sets expectations. |
| `tx.amount_expect` | `uint64` | Amount expected by payee (may be `0` at creation). |
| `tx.payer_version`, `tx.payee_version` | `uint64` | Monotonic counters used during sync to prevent stale updates. |
| `tx.promise` | `json` | Serialized promise proof binding stake, cheque, and payment terms. |
| `tx.cheque` | `string` | Cheque ID assigned to the transaction. |
| `tx.cheque_amount` | `uint64` | Sum of cheque inputs currently locked. |
| `tx.staking_amount` | `uint64` | Value of the stake UTXO reserved for this payment. |
| `tx.sync_payer` | `json` | Copy of the payer's sync descriptor if provided. |
| `tx.sync_payee` | `json` | Copy of the payee's sync descriptor if provided. |
| `tx.create_at` | `int64` | Unix timestamp (seconds) when the record was created. |
| `tx.commit` | `int` | Commit status flag (0 = not committed). |
| `tx.freeze` | `bool` | Whether the transaction is frozen pending resolution. |
| `tx.message` | `string` | Echo of the payer-supplied memo. |
| `tx.fees` | `uint64` | Current fees in satoshis. |
| `tx.staking_utxo` | `string` | Outpoint string referencing the stake input. |

### Error Responses

Errors use the wrapper defined in `api.Response`:

```json
{
  "error": {
    "code": -1,
    "message": "tx not owned"
  }
}
```

Common error cases:

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx id is required` | Missing `id`. |
| `400 Bad Request` | `-1` | `stake not found` | No eligible stake or invalid `stake` ID (`ErrStakeNotFound`). |
| `400 Bad Request` | `-1` | `cheque already used` | Selected cheque is in use (`ErrChequeUsed`). |
| `403 Forbidden` | `-1` | `permission denied` | Caller not in whitelist when enabled. |
| `500 Internal Server Error` | `-1` | `<details>` | Unexpected backend issue (database or coin RPC). |

## Idempotency and Concurrency

- The transaction `id` must be unique.  Reusing it after a successful call will
  return the existing record.  On failure, the payer should release locked
  cheques before retrying.
- When cheques fail to reserve or other errors occur, walletd resets the
  `in_use` flag for affected cheques before returning.

## Related APIs

- [/v1/transactions/update_amount](v1_transactions_update_amount.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/sync_peer](v1_transactions_sync_peer.md)
- [/v1/transactions/burn](v1_transactions_burn.md)
