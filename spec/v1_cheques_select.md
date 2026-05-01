# /v1/cheques/select

Select cheques that satisfy a target amount using a specified strategy.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/cheques/select`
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
  "amount": 75000,
  "strategy": "largest"
}
```

### Schema

JSON object matching `api.SelectChequeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `amount` | `uint64` | Yes | Total target amount in satoshis. |
| `strategy` | `string` | No | Selection strategy (`largest`, `random`, `minimize`, `prefer`). Defaults to `largest`. |

## Response

### Example

```json
{
  "result": {
    "cheques": [
      {
        "id": "cq_01f8zvb1",
        "amount": 50000,
        "in_use": false,
        "out_point": "abcd...:0",
        "height": 145670,
        "used_at": 0
      },
      {
        "id": "cq_01f8zvb2",
        "amount": 30000,
        "in_use": false,
        "out_point": "abcd...:1",
        "height": 145671,
        "used_at": 0
      }
    ]
  }
}
```

### Schema

`api.SelectChequeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `cheques` | `array<ChequeData>` | Selected cheques (see [`/v1/cheques/list`](v1_cheques_list.md#schema)). |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON or missing amount. |
| `400 Bad Request` | `-1` | `cheque not found` | No cheques available to satisfy the amount. |

## Related APIs

- [/v1/cheques/create](v1_cheques_create.md)
- [/v1/cheques/list](v1_cheques_list.md)
- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/cheques/cheque2cheque](v1_cheques_cheque2cheque.md)
