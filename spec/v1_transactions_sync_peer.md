# /v1/transactions/sync_peer

Synchronise transaction state with a counterparty wallet.  This endpoint is
invoked peer-to-peer to exchange updates outside of the REST client flow.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/sync_peer`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key.  The server
  verifies that embedded sync descriptors reference the same A7.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). Must match the `a7` fields inside the payload. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional request identifier. |

## Request

### Example

```json
{
  "to_payer": [
    {
      "id": "tx_20251120_0001",
      "payer": "A7PAYER1234567890",
      "payee": "A7PAYEE0987654321",
      "amount_expect": 83000,
      "fees": 450,
      "payee_version": 3,
      "commit_hash": "a3b47c9d02...",
      "commit_at": 1732050000,
      "commit": 1,
      "payee_error": "",
      "spent_tx": "",
      "burn_hash": "",
      "burned": false,
      "burned_at": 0
    }
  ],
  "to_payee": [
    {
      "id": "tx_20251120_0001",
      "payer": "A7PAYER1234567890",
      "payee": "A7PAYEE0987654321",
      "signed_cheque": "base64cheque...",
      "amount": 82000,
      "payer_version": 2
    }
  ],
  "created": [
    {
      "id": "tx_20251120_0002",
      "payer": "A7PAYEE0987654321",
      "payee": "A7PAYER1234567890",
      "sync_payer": "{\"protocol\":\"http\",\"a7\":\"A7PAYEE0987654321\",\"endpoint\":\"https://payee.example.com/walletd\"}",
      "sync_payee": "{\"protocol\":\"http\",\"a7\":\"A7PAYER1234567890\",\"endpoint\":\"https://payer.example.com/walletd\"}",
      "create_at": 1732047400
    }
  ]
}
```

### Schema

JSON object matching `api.SyncRequest`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `to_payer` | `array<SyncToPayerPayload>` | No | Updates destined for the payer. |
| `to_payee` | `array<SyncToPayeePayload>` | No | Updates destined for the payee. |
| `created` | `array<api.TxData>` | No | New transactions created by the caller for the counterparty. |

`SyncToPayerPayload` fields:

| Field | Type | Description |
|-------|------|-------------|
| `id` | `string` | Transaction ID. |
| `payer` | `string` | Payer A7. |
| `payee` | `string` | Payee A7. |
| `amount_expect` | `uint64` | Updated expectation amount. |
| `fees` | `uint64` | Updated fee. |
| `payee_version` | `uint64` | Version counter from the payee. |
| `commit_hash` | `string` | Commit hash if available. |
| `commit_at` | `int64` | Commit timestamp. |
| `commit` | `int` | Commit status flag. |
| `payee_error` | `string` | Error message from payee validation. |
| `spent_tx` | `string` | Conflicting spend transaction hash. |
| `burn_hash` | `string` | Burn transaction hash. |
| `burned` | `bool` | Whether the transaction has been burned. |
| `burned_at` | `int64` | Timestamp when burned. |

`SyncToPayeePayload` fields:

| Field | Type | Description |
|-------|------|-------------|
| `id` | `string` | Transaction ID. |
| `payer` | `string` | Payer A7. |
| `payee` | `string` | Payee A7. |
| `signed_cheque` | `string` | Base64-encoded signed cheque. |
| `amount` | `uint64` | Amount authorised by the payer. |
| `payer_version` | `uint64` | Version counter from the payer. |

The `created` array uses the same `api.TxData` schema as `/v1/transactions/create`.

## Response

### Example

```json
{
  "result": {
    "failed": ["tx_20251120_0001"]
  }
}
```

### Schema

`api.SyncAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `failed` | `array<string>` | Transaction IDs that failed to process. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON or mismatched payload. |
| `400 Bad Request` | `-1` | `tx not owned` | Caller identity mismatches embedded `a7` fields. |

## Related APIs

- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/update_amount](v1_transactions_update_amount.md)
- [/v1/transactions/update_amount_expect](v1_transactions_update_amount_expect.md)
- [/v1/chat/sync_peer](v1_chat_sync_peer.md)
