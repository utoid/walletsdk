# /v1/wallet/delegate/SendToAddress

Forward a `SendToAddress` RPC call to the underlying UTOcoin node via walletd.
Only whitelisted callers may invoke delegate endpoints.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/wallet/delegate/SendToAddress`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key and permitted by
  the delegate whitelist.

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
  "address": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqp0u8n",
  "amount": 50000
}
```

### Schema

JSON object matching `api.SendToAddressRequest`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `address` | `string` | Yes | Destination address. |
| `amount` | `int64` | Yes | Amount in satoshis. |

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

`api.HashResponse` fields:

| Field | Type | Description |
|-------|------|-------------|
| `hash` | `string` | Transaction hash returned by the node. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `403 Forbidden` | `-1` | `permission denied` | Caller not on delegate whitelist. |
| `400 Bad Request` | `-1` | `<rpc error>` | Underlying RPC failure. |

## Related APIs

- [/v1/wallet/delegate/GetUtxo](v1_wallet_delegate_GetUtxo.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/cheques/cash](v1_cheques_cash.md)
