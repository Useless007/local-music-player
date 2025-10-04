# HTTP API Contracts

## Base URL

`http://<server-ip>:8080/api`

## Authentication

None required (LAN trust model)

## Rate Limiting

- 10 requests per minute per IP address
- Exceeded: 429 Too Many Requests

## Endpoints

### POST /queue

Add a YouTube link to the queue.

**Request:**

```json
{
  "url": "https://www.youtube.com/watch?v=VIDEO_ID"
}
```

**Response (Success - 201 Created):**

```json
{
  "id": 123,
  "youtube_id": "VIDEO_ID",
  "title": "Song Title",
  "duration": 240,
  "thumbnail": "https://img.youtube.com/vi/VIDEO_ID/default.jpg",
  "status": "queued",
  "added_at": "2025-10-04T12:00:00Z"
}
```

**Response (Error - 400 Bad Request):**

```json
{
  "error": "Invalid YouTube URL"
}
```

**Response (Error - 409 Conflict):**

```json
{
  "error": "Track already in queue"
}
```

### GET /queue

Retrieve current queue and playing track.

**Response (200 OK):**

```json
{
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
      "requested_by": "192.168.1.100"
    }
  ]
}
```

### POST /control/play

Resume playback or play specific track.

**Request (Resume):**

```json
{}
```

**Request (Play Specific):**

```json
{
  "track_id": 124
}
```

**Response (Success - 200 OK):**

```json
{
  "status": "playing",
  "track_id": 124
}
```

**Response (Error - 404 Not Found):**

```json
{
  "error": "Track not found"
}
```

### POST /control/pause

Pause current playback.

**Response (200 OK):**

```json
{
  "status": "paused"
}
```

### POST /control/skip

Skip to next track.

**Response (200 OK):**

```json
{
  "status": "skipped",
  "next_track_id": 125
}
```

### DELETE /queue/:id

Remove a track from queue.

**Response (200 OK):**

```json
{
  "status": "removed"
}
```

**Response (Error - 404 Not Found):**

```json
{
  "error": "Track not found"
}
```

### GET /status

Get current playback status.

**Response (200 OK):**

```json
{
  "playing": {
    "id": 123,
    "title": "Song Title",
    "progress": 120,
    "duration": 240
  },
  "queue_length": 5
}
```

### GET /health

Server health check.

**Response (200 OK):**

```json
{
  "status": "healthy",
  "uptime": "1h 30m",
  "version": "1.0.0"
}
```

## Error Response Format

```json
{
  "error": "Error message",
  "code": "ERROR_CODE"
}
```

## Common HTTP Status Codes

- 200: Success
- 201: Created
- 400: Bad Request
- 404: Not Found
- 409: Conflict
- 429: Too Many Requests
- 500: Internal Server Error
