# /v1/transactions/commit

Commit a verified transaction to the blockchain.  Only the payee may call this
endpoint after verifying the payer's promise.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/commit`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the payee's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). Must equal the transaction payee. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional client request identifier. |

## Request

### Example

```json
{
  "id": "tx_20251120_0001",
  "sync": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.CommitTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to commit. |
| `sync` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Optional transport descriptor for notifying the payer after commit. |

## Response

### Example

```json
{
  "result": {
    "hash": "a3b47c9d02..."
  }
}
```

### Schema

`api.CommitTxAck` contains the commitment hash:

| Field | Type | Description |
|-------|------|-------------|
| `hash` | `string` | Hex-encoded commitment transaction hash. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |
| `400 Bad Request` | `-1` | `tx cheque0 already burned` | Cheque has been burned; cannot commit. |
| `400 Bad Request` | `-1` | `tx cheque0 already spent` | Cheque UTXO already spent elsewhere. |
| `400 Bad Request` | `-1` | `invalid tx` | Promise validation failed. |
| `400 Bad Request` | `-1` | `tx already committed` | Transaction already committed. |
| `400 Bad Request` | `-1` | `tx not owned` | Caller not authorised (not payee). |

## Related APIs

- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/validate](v1_transactions_validate.md)
- [/v1/transactions/confirm](v1_transactions_confirm.md)
- [/v1/transactions/burn](v1_transactions_burn.md)
