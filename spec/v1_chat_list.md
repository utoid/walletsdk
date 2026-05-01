# /v1/chat/list

List chat messages with optional filtering and pagination controls.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/chat/list`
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
  "peer": "A7PAYEE0987654321",
  "limit": 50,
  "after": 1732040000
}
```

### Schema

JSON object matching `api.ListChatReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `peer` | `string` | No | Filter direct messages with the specified A7. |
| `group` | `string` | No | Filter messages within a group ID. |
| `scope` | `string` | No | Limit to `direct` or `group`. |
| `limit` | `uint32` | No | Maximum results (default 20). |
| `before` | `int64` | No | Only messages created before this Unix timestamp. |
| `after` | `int64` | No | Only messages created after this Unix timestamp. |

## Response

### Example

```json
{
  "result": {
    "messages": [
      {
        "id": "chat_20251120_0001",
        "from": "A7PAYER1234567890",
        "to": "A7PAYEE0987654321",
        "body": "Payment submitted.",
        "scope": "direct",
        "kind": "direct_message",
        "created_at": 1732046500,
        "delivered_at": 0,
        "vector_clock": {"A7PAYER1234567890": 12},
        "signature": "base64signature..."
      }
    ]
  }
}
```

### Schema

`api.ListChatAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `messages` | `array<api.ChatMessage>` | Chat messages ordered by creation time descending. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |

## Related APIs

- [/v1/chat/send](v1_chat_send.md)
- [/v1/chat/sync_peer](v1_chat_sync_peer.md)
- [/v1/contacts/list](v1_contacts_list.md)
- [/v1/transactions/list](v1_transactions_list.md)
