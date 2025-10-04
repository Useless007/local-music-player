# Data Model: LAN Music Control System

## Database Schema

### SQLite Database: music.db

#### Table: tracks

```sql
CREATE TABLE tracks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    youtube_id TEXT NOT NULL UNIQUE,
    url TEXT NOT NULL,
    title TEXT NOT NULL,
    duration INTEGER NOT NULL, -- seconds
    thumbnail TEXT,
    requested_by TEXT NOT NULL, -- IP address
    status TEXT NOT NULL CHECK (status IN ('queued', 'playing', 'played', 'removed', 'error')),
    added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    started_at DATETIME,
    ended_at DATETIME,
    error_msg TEXT
);
```

### Entity Relationships

- **Track**: Central entity representing a music item
  - Unique by youtube_id to prevent duplicates
  - Status transitions: queued → playing → played
  - Error status for failed processing
  - Timestamps track lifecycle

### Data Constraints

- youtube_id: Must be valid YouTube video ID (11 characters)
- url: Full YouTube URL for reference
- duration: Positive integer in seconds
- status: Enumerated values only
- requested_by: Client IP address (IPv4 or IPv6)

### Indexes

```sql
CREATE INDEX idx_tracks_status ON tracks(status);
CREATE INDEX idx_tracks_added_at ON tracks(added_at);
CREATE INDEX idx_tracks_youtube_id ON tracks(youtube_id);
```

### Data Retention

- Played tracks retained for 30 days
- Automatic cleanup via scheduled job
- Removed tracks deleted immediately

### Migration Strategy

- Initial schema creation on first run
- Version tracking in separate table (future-proofing)
- Backward compatibility for status changes

### Performance Considerations

- Indexes on frequently queried fields
- Connection pooling (single writer, multiple readers)
- Vacuum operation for space reclamation

### Backup Strategy

- File-based copy of music.db
- Include in version control for development
- Manual backup before deployments
