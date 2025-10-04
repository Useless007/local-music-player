# WebSocket API Contracts

## Connection

- Endpoint: `ws://<server-ip>:8080/ws`
- Protocol: WebSocket
- No authentication required

## Message Format

All messages are JSON objects.

### Server → Client Messages

#### queue_updated

Sent when queue changes (add, remove, status change).

```json
{
  "type": "queue_updated",
  "data": {
    "playing": {
      "id": 123,
      "title": "Current Song",
      "progress": 45
    },
    "queue": [
      {
        "id": 124,
        "title": "Next Song",
        "duration": 180,
        "requested_by": "192.168.1.100",
        "status": "queued"
      }
    ]
  }
}
```

#### track_started

Sent when a new track begins playing.

```json
{
  "type": "track_started",
  "data": {
    "id": 123,
    "title": "Song Title",
    "duration": 240,
    "requested_by": "192.168.1.100"
  }
}
```

#### track_progress

Sent periodically during playback (every 5 seconds).

```json
{
  "type": "track_progress",
  "data": {
    "id": 123,
    "progress": 45,
    "duration": 240
  }
}
```

#### track_ended

Sent when current track finishes.

```json
{
  "type": "track_ended",
  "data": {
    "id": 123,
    "reason": "finished"
  }
}
```

#### error

Sent when an error occurs.

```json
{
  "type": "error",
  "data": {
    "message": "Failed to load track",
    "track_id": 123
  }
}
```

### Client → Server Messages (Optional)

Currently not implemented. All control through HTTP API.

## Connection Management

### Connection Establishment

- Client connects to `/ws`
- No handshake required
- Server accepts connection immediately

### Disconnection

- Client can disconnect at any time
- Server handles disconnections gracefully
- No reconnection logic required (clients can reconnect manually)

### Heartbeat

- No explicit heartbeat
- WebSocket ping/pong for connection health

## Error Handling

- Invalid messages are ignored
- Connection errors logged on server
- Clients should handle disconnection and reconnect if needed

## Performance

- Messages sent only when state changes
- Progress updates throttled to reduce bandwidth
- Suitable for 10-20 concurrent LAN connections
