# /v1/transactions/update_amount_expect

Update the amount expected by the payee for a pending transaction.  The payee
sets the absolute amount they intend to receive, enabling negotiation with the
payer before commitment.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/update_amount_expect`
- **Content-Type:** `application/json`
- **Authentication:** Requests must be signed with the payee's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). Must be the transaction payee. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional client request identifier. |

## Request

### Example

```json
{
  "id": "tx_20251120_0001",
  "amount": 83000,
  "sync": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.UpdateAmountReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to update. |
| `amount` | `int64` | Yes | Absolute amount (satoshis) expected by the payee. |
| `sync` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Optional transport descriptor for notifying the counterparty. |

## Response

### Example

```json
{
  "result": {}
}
```

### Schema

`api.UpdateTxAck` is an empty object.  A successful call returns `200 OK` with
an empty `result`.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID. |
| `400 Bad Request` | `-1` | `tx not owned` | Caller does not match the transaction payee. |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |
| `403 Forbidden` | `-1` | `permission denied` | Caller blocked by whitelist. |

## Related APIs

- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/update_amount](v1_transactions_update_amount.md)
- [/v1/transactions/update_fee](v1_transactions_update_fee.md)
- [/v1/transactions/sync_peer](v1_transactions_sync_peer.md)
