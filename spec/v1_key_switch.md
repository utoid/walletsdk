# /v1/key/switch

Rotate the payee key, generating a new receiving address and retiring the old
one.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/key/switch`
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
  "old_address": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqp0u8n",
  "reason": "Key rotation due to device upgrade"
}
```

### Schema

JSON object matching `api.SwitchKeyReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `old_address` | `string` | Yes | Payee address being rotated out. |
| `reason` | `string` | No | Free-form reason for audit logs. |

## Response

### Example

```json
{
  "result": {
    "new_address": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqr0c3k"
  }
}
```

### Schema

`api.SwitchKeyAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `new_address` | `string` | Newly generated payee address. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON or missing `old_address`. |
| `400 Bad Request` | `-1` | `invalid a7` | Caller identity invalid. |

## Related APIs

- [/v1/key/payee_address](v1_key_payee_address.md)
- [/v1/contacts/create](v1_contacts_create.md)
- [/v1/transactions/create](v1_transactions_create.md)
