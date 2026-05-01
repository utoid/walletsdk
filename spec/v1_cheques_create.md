# /v1/cheques/create

Create a new cheque by spending wallet funds into a cheque script.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/cheques/create`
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
  "amount": 100000
}
```

### Schema

JSON object matching `api.CreateChequeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `amount` | `uint64` | Yes | Cheque amount in satoshis. |

## Response

### Example

```json
{
  "result": {
    "id": "cq_01f8zvb1",
    "hash": "abcd1234..."
  }
}
```

### Schema

`api.CreateChequeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `id` | `string` | New cheque identifier. |
| `hash` | `string` | On-chain transaction hash producing the cheque. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON or missing amount. |

## Related APIs

- [/v1/cheques/list](v1_cheques_list.md)
- [/v1/cheques/select](v1_cheques_select.md)
- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/cheques/cheque2cheque](v1_cheques_cheque2cheque.md)
