# /v1/stakes/balance

Return aggregate stake balances grouped by status.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/stakes/balance`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body (even though body is empty). |
| `X-Wallet-ReqId` | No | Optional request identifier. |

## Request

### Example

```json
{}
```

### Schema

An empty JSON object (`api.StakeBalanceReq` has no fields).

## Response

### Example

```json
{
  "result": {
    "total": {"amount": 240000, "count": 2},
    "redeemable": {"amount": 120000, "count": 1},
    "redeemed": {"amount": 0, "count": 0},
    "locked": {"amount": 120000, "count": 1},
    "burned": {"amount": 0, "count": 0}
  }
}
```

### Schema

`api.StakeBalanceAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `total` | `BalanceItem` | Total staked amount and count. |
| `redeemable` | `BalanceItem` | Stakes that can be redeemed now. |
| `redeemed` | `BalanceItem` | Stakes already redeemed. |
| `locked` | `BalanceItem` | Stakes still locked. |
| `burned` | `BalanceItem` | Stakes that have been burned. |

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

- [/v1/stakes/list](v1_stakes_list.md)
- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/stakes/redeem](v1_stakes_redeem.md)
- [/v1/cheques/balance](v1_cheques_balance.md)
