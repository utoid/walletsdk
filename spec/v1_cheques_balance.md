# /v1/cheques/balance

Return aggregate cheque balances by status.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/cheques/balance`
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
{}
```

### Schema

`api.ChequeBalanceReq` has no fields; send an empty JSON object.

## Response

### Example

```json
{
  "result": {
    "total": {"amount": 200000, "count": 4},
    "in_use": {"amount": 50000, "count": 1},
    "available": {"amount": 150000, "count": 3}
  }
}
```

### Schema

`api.ChequeBalanceAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `total` | `BalanceItem` | Total cheque amount and count. |
| `in_use` | `BalanceItem` | Cheques currently reserved. |
| `available` | `BalanceItem` | Cheques free to spend. |

`BalanceItem` structure:

| Field | Type | Description |
|-------|------|-------------|
| `amount` | `uint64` | Sum in satoshis. |
| `count` | `uint64` | Number of items. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `403 Forbidden` | `-1` | `permission denied` | Caller blocked by whitelist. |

## Related APIs

- [/v1/cheques/list](v1_cheques_list.md)
- [/v1/cheques/select](v1_cheques_select.md)
- [/v1/cheques/create](v1_cheques_create.md)
- [/v1/stakes/balance](v1_stakes_balance.md)
