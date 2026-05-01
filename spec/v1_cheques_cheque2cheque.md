# /v1/cheques/cheque2cheque

Consolidate several cheques into a new cheque, optionally specifying an output
amount and destination address.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/cheques/cheque2cheque`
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
  "cheque_ids": ["cq_01f8zvb1", "cq_01f8zvb2"],
  "fees": 500,
  "force": false,
  "amount": 0,
  "address": ""
}
```

### Schema

JSON object matching `api.ChequeToChequeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `cheque_ids` | `array<string>` | Yes | IDs of cheques to consolidate. |
| `fees` | `uint64` | Yes | Transaction fee in satoshis. |
| `force` | `bool` | No | Force conversion even if checks fail. |
| `amount` | `uint64` | No | Amount for the new cheque (0 = use full sum). |
| `address` | `string` | No | Destination address (empty = self address). |

## Response

### Example

```json
{
  "result": {
    "hash": "c0ffee..."
  }
}
```

### Schema

`api.ChequeToChequeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `hash` | `string` | Consolidation transaction hash. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `cheque not found` | One or more cheques unavailable. |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/cheques/list](v1_cheques_list.md)
- [/v1/cheques/create](v1_cheques_create.md)
- [/v1/cheques/cash](v1_cheques_cash.md)
- [/v1/stakes/create](v1_stakes_create.md)
