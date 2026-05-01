# /v1/contacts/create

Create a contact entry that stores counterparty addressing details and optional
sync transport metadata.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/contacts/create`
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
  "nickname": "alice",
  "comment": "Preferred supplier",
  "payee_address": "uto1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqp0u8n",
  "to_a7": "A7PAYEE0987654321",
  "payee_wallet": {
    "protocol": "http",
    "a7": "A7PAYEE0987654321",
    "endpoint": "https://alice.example.com/walletd"
  }
}
```

### Schema

JSON object matching `api.CreateContactReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `nickname` | `string` | Yes | Unique contact identifier. |
| `comment` | `string` | No | Informational note. |
| `payee_address` | `string` | Yes | Counterparty payee address. |
| `to_a7` | `string` | Yes | Counterparty A7 identity. |
| `payee_wallet` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Remote wallet transport for sync. |

## Response

### Example

```json
{
  "result": {}
}
```

### Schema

`api.CreateContactAck` is an empty object.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON or missing required fields. |
| `400 Bad Request` | `-1` | `invalid a7` | Counterparty A7 fails validation. |

## Related APIs

- [/v1/contacts/list](v1_contacts_list.md)
- [/v1/contacts/delete](v1_contacts_delete.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/chat/send](v1_chat_send.md)
