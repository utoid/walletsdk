# /v1/contacts/delete

Delete a stored contact by nickname or A7.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/contacts/delete`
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

JSON object matching `api.DeleteContactReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `nickname` | `string` | No | Contact nickname to delete. |
| `to_a7` | `string` | No | Contact A7 to delete. |

At least one of `nickname` or `to_a7` must be provided.

## Response

### Example

```json
{
  "result": {}
}
```

### Schema

`api.DeleteContactAck` is an empty object.

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Missing both identifier fields or malformed JSON. |

## Related APIs

- [/v1/contacts/create](v1_contacts_create.md)
- [/v1/contacts/list](v1_contacts_list.md)
- [/v1/transactions/create](v1_transactions_create.md)
- [/v1/chat/send](v1_chat_send.md)
