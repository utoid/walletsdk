# /v1/transactions/validate

Validate the on-chain status and safety of a transaction without committing it.
The payee typically invokes this to ensure stake lock time and confirmations are
sufficient.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/validate`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional request identifier. |

## Request

### Example

```json
{
  "id": "tx_20251120_0001",
  "min_lock_time": 1024,
  "confirms": 10
}
```

### Schema

JSON object matching `api.ValidateTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to validate. |
| `min_lock_time` | `int64` | No | Minimum acceptable lock time (blocks). Defaults to 1024. |
| `confirms` | `int64` | No | Minimum required confirmations. Defaults to 10. |

## Response

### Example

```json
{
  "result": {
    "commit_hash": "a3b47c9d02...",
    "burn_hash": ""
  }
}
```

### Schema

`api.ValidateTxAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `commit_hash` | `string` | Commitment transaction hash when already committed, else empty. |
| `burn_hash` | `string` | Burn transaction hash if the cheque was burned, else empty. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |
| `400 Bad Request` | `-1` | `<verification error>` | Underlying validation failure (e.g. insufficient lock time). |

## Related APIs

- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/confirm](v1_transactions_confirm.md)
- [/v1/transactions/burn](v1_transactions_burn.md)
