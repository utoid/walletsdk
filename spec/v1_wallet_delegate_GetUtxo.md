# /v1/wallet/delegate/GetUtxo

Query an outpoint from the underlying node to verify whether it remains
unspent.  Only callers approved by the delegate whitelist may use this
endpoint.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/wallet/delegate/GetUtxo`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key and whitelisted.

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
  "outpoint": "deadbeef...:0",
  "script_pub_key": "512102ab...21020c...",
  "block_height": 145600
}
```

### Schema

JSON object matching `api.GetUtxoRequest`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `outpoint` | `string` | Yes | Outpoint in `txid:index` format. |
| `script_pub_key` | `string` (base64) | Yes | ScriptPubKey bytes. |
| `block_height` | `uint32` | Yes | Block height hint for the UTXO. |

## Response

### Example

```json
{
  "result": {
    "txid": "deadbeef...",
    "vout": 0,
    "height": 145610,
    "amount": 0.00120000,
    "script_pub_key": "512102ab...21020c...",
    "confirmations": 90
  }
}
```

### Schema

`api.GetUtxoResponse` embeds `utoclient.GetUtxoResp`. Typical fields include:

| Field | Type | Description |
|-------|------|-------------|
| `txid` | `string` | Transaction hash of the UTXO. |
| `vout` | `int` | Output index. |
| `height` | `int64` | Block height containing the UTXO. |
| `amount` | `float64` | Amount in coins. |
| `script_pub_key` | `string` | Hex-encoded script. |
| `confirmations` | `int64` | Current confirmation count. |

Exact fields follow the node's `getcfilter`/`getutxo` response schema.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `403 Forbidden` | `-1` | `permission denied` | Caller not on whitelist. |
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |
| `404 Not Found` | `-1` | `utxo not found` | Outpoint is spent or unavailable. |

## Related APIs

- [/v1/wallet/delegate/SendToAddress](v1_wallet_delegate_SendToAddress.md)
- [/v1/transactions/validate](v1_transactions_validate.md)
- [/v1/transactions/commit](v1_transactions_commit.md)
