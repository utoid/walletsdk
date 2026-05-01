# /v1/stakes/create

Lock selected cheques into a stake UTXO that can back future transactions.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/stakes/create`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key (payer).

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
  "amount": 120000,
  "lock_time": 2048,
  "cheque_ids": ["cq_01f8zvb1", "cq_01f8zvb2"],
  "fees": 600,
  "force": false
}
```

### Schema

JSON object matching `api.CreateStakeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `amount` | `uint64` | Yes | Total stake amount in satoshis. |
| `lock_time` | `int64` | Yes | Lock time (in blocks). |
| `cheque_ids` | `array<string>` | No | Cheque IDs to consume; if omitted the wallet selects suitable cheques. |
| `fees` | `uint64` | Yes | Stake transaction fee in satoshis. |
| `force` | `bool` | No | Force staking even if wallet detects potential duplicates. |

## Response

### Example

```json
{
  "result": {
    "id": "stake_8f9ac5b2"
  }
}
```

### Schema

`api.CreateStakeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `id` | `string` | Newly created stake identifier. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `cheque not found` | One or more specified cheques are unavailable. |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/stakes/list](v1_stakes_list.md)
- [/v1/stakes/redeem](v1_stakes_redeem.md)
- [/v1/stakes/update_fee](v1_stakes_update_fee.md)
- [/v1/cheques/create](v1_cheques_create.md)
