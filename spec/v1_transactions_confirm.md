# /v1/transactions/confirm

Retrieve the confirmation requirements for committing or burning a transaction.
Useful for user interfaces to display how many blocks remain before finality.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/confirm`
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
  "id": "tx_20251120_0001"
}
```

### Schema

JSON object matching `api.ConfirmTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to inspect. |

## Response

### Example

```json
{
  "result": {
    "commit_confirms": 10,
    "burn_confirms": 10
  }
}
```

### Schema

`api.ConfirmTxAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `commit_confirms` | `int64` | Required number of confirmations for the commit transaction. |
| `burn_confirms` | `int64` | Required number of confirmations for the burn transaction. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |

## Related APIs

- [/v1/transactions/validate](v1_transactions_validate.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/burn](v1_transactions_burn.md)
- [/v1/transactions/create](v1_transactions_create.md)
