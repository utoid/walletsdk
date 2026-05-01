# /v1/contacts/list

List stored contacts filtered by nickname or A7 identity.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/contacts/list`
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
  "nickname": "alice"
}
```

### Schema

JSON object matching `api.ListContactsReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `nickname` | `string` | No | Filter contacts by nickname. |
| `to_a7` | `string` | No | Filter contacts by counterparty A7. |

## Response

### Example

```json
{
  "result": {
    "contacts": [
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
    ]
  }
}
```

### Schema

`api.ListContactsAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `contacts` | `array<Contact>` | Array of contacts. Each `Contact` includes `nickname`, `comment`, `payee_address`, `to_a7`, and `payee_wallet` (raw JSON). |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/contacts/create](v1_contacts_create.md)
- [/v1/contacts/delete](v1_contacts_delete.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/chat/list](v1_chat_list.md)
