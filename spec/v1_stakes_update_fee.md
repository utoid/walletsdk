# /v1/stakes/update_fee

Adjust the fee for an in-flight stake transaction.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/stakes/update_fee`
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
  "fee": 700
}
```

### Schema

JSON object matching `api.UpdateStakeFeeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Stake ID to update. |
| `fee` | `uint64` | Yes | New fee in satoshis. |

## Response

### Example

```json
{
  "result": {}
}
```

### Schema

`api.UpdateStakeFeeAck` is an empty object.  Success returns `200 OK` with an
empty `result`.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `stake not found` | Unknown stake ID. |

## Related APIs

- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/stakes/redeem](v1_stakes_redeem.md)
- [/v1/stakes/list](v1_stakes_list.md)
- [/v1/transactions/update_fee](v1_transactions_update_fee.md)
