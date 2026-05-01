# /v1/transactions/update_amount

Update the payer-visible amount of a pending transaction.  The caller (payer)
sets the absolute amount that has been authorised so far; the value overwrites
the previous amount tracked for the transaction.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/transactions/update_amount`
- **Content-Type:** `application/json`
- **Authentication:** Requests must be signed with the payer's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). Must match the transaction payer. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional client request identifier. |

Requests with missing or invalid signatures are rejected with `400 Bad
Request` (`ErrInvalidSigned`).

## Request

### Example

```json
{
  "id": "tx_20251120_0001",
  "amount": 82000,
  "sync": {
    "protocol": "http",
    "a7": "A7PAYEE0987654321",
    "endpoint": "https://payee.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.UpdateAmountReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Transaction ID to update. |
| `amount` | `int64` | Yes | Absolute amount (satoshis) authorised by the payer. |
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
an empty `result` object.  Failures surface in the `error` wrapper.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `tx not found` | Unknown transaction ID or not cached locally (`ErrTxNotFound`). |
| `400 Bad Request` | `-1` | `tx not owned` | Caller does not match the transaction payer (`ErrTxNotOwned`). |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON (`ErrInvalidBody`). |
| `403 Forbidden` | `-1` | `permission denied` | Caller blocked by whitelist. |

## Related APIs

- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/transactions/update_amount_expect](v1_transactions_update_amount_expect.md)
- [/v1/transactions/update_fee](v1_transactions_update_fee.md)
- [/v1/transactions/sync_peer](v1_transactions_sync_peer.md)
