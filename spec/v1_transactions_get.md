# /v1/transactions/get

Fetch a single transaction record.  Optionally provides sync metadata so the
counterparty can be updated during reconciliation.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/get`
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
  "id": "tx_20251120_0001",
  "sync": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.GetTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to fetch. |
| `sync` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Optional transport descriptor to attach for future sync. |

## Response

### Example

```json
{
  "result": {
    "tx": {
      "id": "tx_20251120_0001",
      "payer": "A7PAYER1234567890",
      "payee": "A7PAYEE0987654321",
      "amount": 82000,
      "amount_expect": 83000,
      "fees": 450,
      "promise": "...",
      "cheque": "cq_01f8zvb1",
      "staking_utxo": "9f4b...:0",
      "commit": 1,
      "commit_hash": "a3b4...",
      "create_at": 1732046400
    }
  }
}
```

### Schema

`api.GetTxAck` wraps a single `api.TxData`:

| Field | Type | Description |
|-------|------|-------------|
| `tx` | `api.TxData` | Full transaction record (see [`/v1/transactions/create`](v1_transactions_create.md#schema)). |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |
| `403 Forbidden` | `-1` | `permission denied` | Caller blocked by whitelist. |

## Related APIs

- [/v1/transactions/list](v1_transactions_list.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/validate](v1_transactions_validate.md)
