# /v1/key/payee_address

Retrieve the wallet's current payee address (Taproot script) for receiving
cheque payments.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/key/payee_address`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Caller A7 identity (base58). |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body (even if empty). |
| `X-Wallet-ReqId` | No | Optional request identifier. |

## Request

### Example

```json
{}
```

### Schema

`api.GetPayeeAddressReq` has no fields.

## Response

### Example

```json
{
  "result": {
    "address": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqp0u8n"
  }
}
```

### Schema

`api.GetPayeeAddressAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `address` | `string` | Payee address encoded for invoices. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `500 Internal Server Error` | `-1` | `<details>` | Failure generating or retrieving the address. |

## Related APIs

- [/v1/key/switch](v1_key_switch.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/contacts/create](v1_contacts_create.md)
