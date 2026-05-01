# /v1/stakes/redeem

Redeem a matured stake back to spendable funds.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/stakes/redeem`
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
  "id": "stake_8f9ac5b2",
  "fee": 500,
  "force": false
}
```

### Schema

JSON object matching `api.RedeemStakeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Stake ID to redeem. |
| `fee` | `uint64` | Yes | Redemption fee in satoshis. |
| `force` | `bool` | No | Force redemption despite warnings. |

## Response

### Example

```json
{
  "result": {
    "hash": "cafe1234..."
  }
}
```

### Schema

`api.RedeemStakeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `hash` | `string` | Redemption transaction hash. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `stake not found` | Unknown stake ID. |

## Related APIs

- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/stakes/list](v1_stakes_list.md)
- [/v1/stakes/balance](v1_stakes_balance.md)
- [/v1/stakes/update_fee](v1_stakes_update_fee.md)
