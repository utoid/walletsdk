# /v1/status

Return high-level status information about the wallet daemon.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/status`
- **Content-Type:** `application/json`
- **Authentication:** Not required; status is publicly accessible. However, the
  handler still accepts signed requests.

## Required HTTP Headers

None.  Clients may omit authentication headers for this endpoint.

## Request

### Example

```json
{}
```

### Schema

`api.StatusReq` has no fields.

## Response

### Example

```json
{
  "result": {
    "current_height": 145700,
    "a7": "A7PAYER1234567890"
  }
}
```

### Schema

`api.StatusAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `current_height` | `int64` | Best block height seen by the daemon. |
| `a7` | `string` | Wallet transport identity. |

## Related APIs

- [/v1/pending/list](v1_pending_list.md)
- [/v1/transactions/list](v1_transactions_list.md)
- [/v1/cheques/balance](v1_cheques_balance.md)
