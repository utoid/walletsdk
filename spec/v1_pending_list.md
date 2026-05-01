# /v1/pending/list

List pending on-chain operations being tracked by the wallet (staking, cheque
minting, burns, etc.).

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/pending/list`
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
  "after": 1732040000
}
```

### Schema

JSON object matching `api.ListPendingReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `after` | `int64` | No | Only pending items created at or after this Unix timestamp. Defaults to 0. |

## Response

### Example

```json
{
  "result": {
    "current_height": 145700,
    "tasks": [
      {
        "source_id": "cq_01f8zvb1",
        "hash": "deadbeef...",
        "height": 0,
        "operate": 1,
        "lock_time": 0,
        "create_at": 1732046400,
        "amount": 100000
      }
    ]
  }
}
```

### Schema

`api.ListPendingAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `current_height` | `int64` | Latest chain height observed by the wallet. |
| `tasks` | `array<PendingItem>` | Pending tasks with fields `source_id`, `hash`, `height`, `operate`, `lock_time`, `create_at`, `amount`. |

`PendingItem.operate` enums:

| Value | Meaning |
|-------|---------|
| `1` | Cash to cheque (`api.CashToCheque`). |
| `2` | Cheque to stake (`api.ChequeToStake`). |
| `3` | Stake redeem (`api.StakeRedeem`). |
| `4` | Stake burn (`api.StakeBurn`). |
| `5` | Cheque commit (`api.ChequeCommit`). |
| `6` | Cheque to cheque (`api.ChequeToCheque`). |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/stakes/create](v1_stakes_create.md)
- [/v1/cheques/create](v1_cheques_create.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
- [/v1/transactions/burn](v1_transactions_burn.md)
