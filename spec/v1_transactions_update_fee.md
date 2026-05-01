# /v1/transactions/update_fee

Adjust the transaction fee proposed by either party.  The payee typically calls
this endpoint to request a new fee so that the pending payment can be mined
faster.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/update_fee`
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
  "fees": 450,
  "sync": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.UpdateFeeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to update. |
| `fees` | `uint64` | Yes | Desired fee in satoshis. |
| `sync` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Optional sync descriptor for notifying the counterparty. |

## Response

### Example

```json
{
  "result": {}
}
```

### Schema

`api.UpdateFeeAck` is an empty object.  A successful update returns `200 OK`
with an empty `result`.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |
| `400 Bad Request` | `-1` | `tx not owned` | Caller identity does not match payer/payee. |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/update_amount](v1_transactions_update_amount.md)
- [/v1/transactions/update_amount_expect](v1_transactions_update_amount_expect.md)
- [/v1/transactions/sync_peer](v1_transactions_sync_peer.md)
