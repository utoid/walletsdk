# /v1/transactions/burn

Burn the stake associated with a transaction when a cheque has been double
spent or the payer misbehaves.  Typically invoked by the payee.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/burn`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the payee's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). Must match the transaction payee. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional request identifier. |

## Request

### Example

```json
{
  "id": "tx_20251120_0001",
  "spent_tx": "bb2a...f6",
  "sync": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.BurnTxReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to burn. |
| `spent_tx` | `string` | No | Hash of the conflicting spend, recorded for audit. |
| `sync` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Optional sync descriptor for informing the payer. |

## Response

### Example

```json
{
  "result": {
    "burn_hash": "c0ffee...",
    "spent_hash": "bb2a...f6"
  }
}
```

### Schema

`api.BurnTxAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `burn_hash` | `string` | Burn transaction hash broadcast to the chain. |
| `spent_hash` | `string` | Conflicting spend hash supplied in the request. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |
| `400 Bad Request` | `-1` | `tx not owned` | Caller not authorised (not payee). |

## Related APIs

- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/validate](v1_transactions_validate.md)
- [/v1/transactions/confirm](v1_transactions_confirm.md)
- [/v1/transactions/sync_peer](v1_transactions_sync_peer.md)
