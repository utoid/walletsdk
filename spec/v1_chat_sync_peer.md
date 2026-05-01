# /v1/chat/sync_peer

Peer-to-peer synchronisation channel for chat messages and vector clocks.

## Endpoint

- **Method:** `POST`
- **Path:** `/v1/chat/sync_peer`
- **Content-Type:** `application/json`
- **Authentication:** Must be signed with the caller's IPv7 key; the server
  validates embedded A7 identifiers.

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
  "messages": [
    {
      "id": "chat_20251120_0002",
      "from": "A7PAYEE0987654321",
      "to": "A7PAYER1234567890",
      "body": "Acknowledged.",
      "scope": "direct",
      "kind": "direct_message",
      "metadata": {"topic": "invoice"},
      "vector_clock": {"A7PAYEE0987654321": 7},
      "signature": "base64signature..."
    }
  ],
  "requests": [
    {
      "scope": "direct",
      "vector_clock": {"A7PAYER1234567890": 12}
    }
  ]
}
```

### Schema

JSON object matching `api.ChatSyncRequest`:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `messages` | `array<api.ChatMessage>` | No | Messages pushed to the peer. |
| `requests` | `array<SyncClockDemand>` | No | Vector-clock demands indicating histories to fetch. |

`SyncClockDemand` fields:

| Field | Type | Description |
|-------|------|-------------|
| `scope` | `string` | `direct` or `group`. |
| `group_id` | `string` | Group identifier when `scope = group`. |
| `vector_clock` | `object` | Map of participant A7 to observed counters. |

## Response

### Example

```json
{
  "result": {
    "failed": [],
    "messages": [
      {
        "id": "chat_20251119_0003",
        "from": "A7PAYER1234567890",
        "to": "A7PAYEE0987654321",
        "body": "Reminder: invoice #42",
        "scope": "direct",
        "kind": "direct_message",
        "created_at": 1731960000,
        "signature": "base64signature..."
      }
    ]
  }
}
```

### Schema

`api.ChatSyncAck` fields:

| Field | Type | Description |
|-------|------|-------------|
| `failed` | `array<string>` | Message IDs that failed to apply. |
| `messages` | `array<api.ChatMessage>` | Messages supplied by the peer in response to vector clock demands. |

### Error Responses

| HTTP Status | Code | Message | Cause |
|-------------|------|---------|-------|
| `400 Bad Request` | `-1` | `invalid body` | Malformed JSON. |
| `400 Bad Request` | `-1` | `invalid signature` | Message signature verification failed. |

## Related APIs

- [/v1/chat/send](v1_chat_send.md)
- [/v1/chat/list](v1_chat_list.md)
- [/v1/transactions/sync_peer](v1_transactions_sync_peer.md)
