# /v1/chat/send

Send a signed chat message (direct or group) to a contact or group.  Messages
are persisted locally and queued for peer synchronisation.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/chat/send`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the sender's IPv7 key.

## Required HTTP Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Wallet-Payer` | Yes | Sender A7 identity (base58). Must match `from`. |
| `X-Wallet-Sign` | Yes | Schnorr signature (base64) over the JSON body. |
| `X-Wallet-ReqId` | No | Optional request identifier. |

## Request

### Example

```json
{
  "id": "chat_20251120_0001",
  "from": "A7PAYER1234567890",
  "to": "A7PAYEE0987654321",
  "body": "Payment submitted.",
  "scope": "direct",
  "kind": "direct_message",
  "metadata": {"topic": "invoice"},
  "vector_clock": {"A7PAYER1234567890": 12},
  "sync_sender": {
    "protocol": "http",
    "a7": "A7PAYER1234567890",
    "endpoint": "https://payer.example.com/walletd"
  },
  "sync_receiver": {
    "protocol": "http",
    "a7": "A7PAYEE0987654321",
    "endpoint": "https://payee.example.com/walletd"
  },
  "signature": "base64signature..."
}
```

### Schema

JSON object matching `api.SendChatReq`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | `string` | Yes | Unique chat message ID (`id.NewIdFromTimestamp`). |
| `from` | `string` | No | Sender A7; inferred from header if omitted. |
| `to` | `string` | Conditional | Required for direct messages. |
| `body` | `string` | Conditional | Required for direct messages. |
| `scope` | `string` | No | `direct` (default) or `group`. |
| `group_id` | `string` | Conditional | Required when `scope = group`. |
| `kind` | `string` | No | Message kind (`direct_message`, `group_message`, etc.). |
| `metadata` | `object` | No | Arbitrary metadata serialized as JSON. |
| `vector_clock` | `object` | No | Map of participant A7 to counter values. |
| `sync_sender` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Transport for syncing back to the sender. |
| `sync_receiver` | [`TransProtocol`](v1_transactions_create.md#transprotocol) | No | Transport for syncing to the receiver. |
| `signature` | `string` | No | Sender signature; generated if omitted and wallet has the private key. |

## Response

### Example

```json
{
  "result": {
    "message": {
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
  }
}
```

### Schema

`api.SendChatAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `message` | `api.ChatMessage` | Persisted message record including timestamps, metadata, and signatures. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `sender required` / `receiver required` / `message body required` | Violated scope-specific requirements. |
| `400 Bad Request` | `-1` | `invalid signature` | Signature verification failed. |

## Related APIs

- [/v1/chat/list](v1_chat_list.md)
- [/v1/chat/sync_peer](v1_chat_sync_peer.md)
- [/v1/contacts/list](v1_contacts_list.md)
- [/v1/transactions/create](v1_transactions_create.md)
