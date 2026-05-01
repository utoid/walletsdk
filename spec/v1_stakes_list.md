# /v1/stakes/list

List stakes owned by the wallet with optional filters.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/stakes/list`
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
  "lock_time": 1024,
  "amount": 50000
}
```

### Schema

JSON object matching `api.ListStakeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `create_after` | `string` | No | ISO 8601 lower bound for creation time. |
| `create_before` | `string` | No | ISO 8601 upper bound for creation time. |
| `lock_time` | `int64` | No | Minimum lock time in blocks. |
| `amount` | `uint64` | No | Minimum stake amount in satoshis. |

## Response

### Example

```json
{
  "result": {
    "stakes": [
      {
        "id": "stake_8f9ac5b2",
        "pub_key": "02ab...",
        "outpoint": "cafe...:1",
        "amount": 120000,
        "lock_time": 2048,
        "state": 2,
        "height": 145678,
        "redeem_hash": "",
        "redeemed_at": 0
      }
    ]
  }
}
```

### Schema

`api.ListStakeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `stakes` | `array<StakeData>` | Stake records.  Each `StakeData` includes `id`, `pub_key`, `outpoint`, `amount`, `lock_time`, `state`, `height`, `redeem_hash`, and `redeemed_at`. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/stakes/redeem](v1_stakes_redeem.md)
- [/v1/stakes/balance](v1_stakes_balance.md)
- [/v1/stakes/update_fee](v1_stakes_update_fee.md)
