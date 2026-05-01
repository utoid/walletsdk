# /v1/transactions/list

List transactions filtered by payer/payee and/or time windows.  Either party can
query their ledger view using this endpoint.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/list`
- **Content-Type:** `application/json`
- **Authentication:** Caller must sign using their IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional client request identifier. |

## Request

### Example

```json
{
  "payer": "A7PAYER1234567890",
  "create_after": "2025-11-01T00:00:00Z",
  "create_before": "2025-11-30T23:59:59Z"
}
```

### Schema

JSON object matching `api.ListTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `payer` | `string` | No | Filter by payer A7. |
| `payee` | `string` | No | Filter by payee A7. |
| `create_after` | `string` | No | ISO 8601 timestamp (RFC3339) for creation lower bound. |
| `create_before` | `string` | No | ISO 8601 timestamp (RFC3339) for creation upper bound. |
| `commit_after` | `string` | No | ISO 8601 timestamp for committed lower bound. |
| `commit_before` | `string` | No | ISO 8601 timestamp for committed upper bound. |

At least one of `payer` or `payee` should be supplied to scope the result set.

## Response

### Example

```json
{
  "result": {
    "txs": [
      {
        "id": "tx_20251120_0001",
        "payer": "A7PAYER1234567890",
        "payee": "A7PAYEE0987654321",
        "amount": 82000,
        "amount_expect": 83000,
        "fees": 450,
        "commit": 1,
        "commit_hash": "a3b4...",
        "create_at": 1732046400,
        "commit_at": 1732050000
      }
    ]
  }
}
```

### Schema

`api.ListTxAck` wraps an array of `api.TxData` objects:

| Field | Type | Description |
|-------|------|-------------|
| `txs` | `array<api.TxData>` | Transactions matching the filters.  Each entry exposes the full transaction record (see [`/v1/transactions/create`](v1_transactions_create.md#schema)). |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |
| `403 Forbidden` | `-1` | `permission denied` | Caller blocked by whitelist. |

## Related APIs

- [/v1/transactions/get](v1_transactions_get.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/validate](v1_transactions_validate.md)
