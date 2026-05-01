# /v1/cheques/cash

Cash a cheque to a specified address, transferring funds out of the wallet.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/cheques/cash`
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
  "id": "cq_01f8zvb1",
  "fee": 400,
  "force": false,
  "address": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqs0m7v"
}
```

### Schema

JSON object matching `api.CashChequeReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Cheque ID to cash. |
| `fee` | `uint64` | Yes | Transaction fee in satoshis. |
| `force` | `bool` | No | Force cashing even if wallet detects conflicts. |
| `address` | `string` | Yes | Destination address (base58/bech32). |

## Response

### Example

```json
{
  "result": {
    "hash": "deadbeef..."
  }
}
```

### Schema

`api.CashChequeAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `hash` | `string` | Cash transaction hash. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `cheque not found` | Unknown cheque ID. |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON or missing address. |

## Related APIs

- [/v1/cheques/list](v1_cheques_list.md)
- [/v1/cheques/select](v1_cheques_select.md)
- [/v1/cheques/cheque2cheque](v1_cheques_cheque2cheque.md)
- [/v1/cheques/balance](v1_cheques_balance.md)
