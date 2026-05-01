# /v1/cheques/list

List cheques managed by the wallet with optional filters.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/cheques/list`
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
  "create_after": "2025-11-01T00:00:00Z",
  "in_use": false,
  "amount": 50000
}
```

### Schema

JSON object matching `api.ListChequeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `create_after` | `string` | No | ISO 8601 lower bound for creation time. |
| `create_before` | `string` | No | ISO 8601 upper bound for creation time. |
| `in_use` | `bool` | No | Filter cheques currently reserved (`true`) or available (`false`). |
| `amount` | `uint64` | No | Minimum cheque amount in satoshis. |

## Response

### Example

```json
{
  "result": {
    "cheques": [
      {
        "id": "cq_01f8zvb1",
        "amount": 100000,
        "in_use": false,
        "out_point": "abcd...:0",
        "height": 145670,
        "used_at": 0
      }
    ]
  }
}
```

### Schema

`api.ListChequeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `cheques` | `array<ChequeData>` | Cheque records.  Each `ChequeData` includes `id`, `amount`, `in_use`, `out_point`, `height`, and `used_at`. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/cheques/create](v1_cheques_create.md)
- [/v1/cheques/select](v1_cheques_select.md)
- [/v1/cheques/balance](v1_cheques_balance.md)
- [/v1/cheques/cash](v1_cheques_cash.md)
