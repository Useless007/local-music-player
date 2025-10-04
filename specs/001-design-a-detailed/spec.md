# Feature Specification: Web-based LAN Music Control System

**Feature Branch**: `001-design-a-detailed`  
**Created**: 2025-10-04  
**Status**: Draft  
**Input**: User description: "Design a detailed technical specification for a web-based LAN music control system.

System Overview:

- The goal is to build a local web app that lets any user on the same LAN send YouTube links to a central playlist, managed by a server connected to a large speaker system.
- The server runs on a MacBook and plays songs directly from YouTube using yt-dlp and mpv.

Tech Stack:

- Frontend: Next.js (single-page dashboard)
- Backend: Go with Fiber framework
- Database: SQLite (for playlist persistence)
- Player: mpv audio player (controlled via IPC)
- YouTube integration: yt-dlp for metadata and direct stream URLs
- Real-time communication: WebSocket for live updates
- Deployment: Local LAN only (bind to 0.0.0.0), not public

Functional Requirements:

1. Allow anyone in the LAN to access the web UI and add YouTube links to the queue.
2. Backend fetches metadata (title, duration, thumbnail) via `yt-dlp --dump-json`.
3. Store each track in SQLite with status (`queued`, `playing`, `played`, `removed`).
4. Backend automatically starts playing if nothing is currently playing.
5. Use `yt-dlp -f bestaudio --get-url` to obtain stream URLs for mpv.
6. mpv runs with `--no-video --input-ipc-server=/tmp/mpv.sock` for remote control.
7. Frontend displays:
   - Now playing track info and progress
   - Queue list (title, duration, added by, status)
   - Controls: Play, Pause, Skip, Remove
   - Input box for new YouTube links
8. Real-time updates via WebSocket (`/ws`) for queue and playback status.
9. No login required; everyone in LAN can add and control playback.
10. Basic rate-limiting to prevent spam (per IP, optional).

Backend API (HTTP):

- `POST /api/queue` — Add YouTube link (body: `{ "url": "<youtube_link>" }`)
- `GET /api/queue` — Get current queue
- `POST /api/control/play` — Resume playback or play specific ID
- `POST /api/control/pause` — Pause playback
- `POST /api/control/skip` — Skip current track
- `DELETE /api/queue/:id` — Remove a track
- `GET /api/status` — Get current playing status (track, progress)
- `GET /api/health` — Server health check

WebSocket:

- Endpoint: `/ws`
- Server → Client events:
  - `queue_updated`, `track_started`, `track_progress`, `track_ended`, `error`
- (Optional) Client → Server messages for control.

Data Model (SQLite):
Table: `tracks`

- id (int, primary key)
- youtube_id (text)
- url (text)
- title (text)
- duration (int, seconds)
- thumbnail (text)
- requested_by (text)
- status (text: queued | playing | played | removed | error)
- added_at (datetime)
- started_at (datetime)
- ended_at (datetime)
- error_msg (text)

Workflow:

1. User submits link → frontend sends POST /api/queue.
2. Backend uses yt-dlp to fetch metadata → store in DB → notify all clients via WS.
3. If player idle → start next queued track.
4. Spawn mpv subprocess → play direct URL.
5. On song end → mark track as played → continue next.
6. WebSocket keeps UI in sync.

Error Handling:

- Validate URLs (accept only YouTube)
- Mark failed downloads as error
- Handle mpv process crash or yt-dlp errors gracefully

Security:

- No authentication (open LAN use)
- Bind only to local IP / LAN
- Optional: limit requests per IP
- Log client IP and actions

Frontend (Next.js):

- One page (dashboard)
- Components:
  - AddTrackForm
  - QueueList
  - NowPlaying
  - PlayerControls
  - WebSocketProvider
- Fetch API + WebSocket integration
- Tailwind CSS for layout
- Optimistic UI updates

Backend (Go Fiber):

- Routes for all HTTP endpoints
- Playback manager (goroutine for controlling mpv)
- DB layer for SQLite
- WebSocket broadcast manager
- Graceful shutdown / restart logic

System Flow Diagram (summary):
User → [Next.js UI] → [Fiber API / WS] → [SQLite + Player Manager] → [yt-dlp + mpv] → Speaker output

Deployment on MacBook:

- Install yt-dlp: `brew install yt-dlp`
- Install mpv: `brew install mpv`
- Run backend: `go run main.go`
- Run frontend: `npm run dev`
- Access via `http://<macbook-ip>:8080` from LAN

Future Features (optional):

- Volume control (via mpv IPC or AppleScript)
- Queue persistence and history view
- Thumbnails cache
- Admin PIN for skip/delete protection
- Mobile-friendly UI

Deliverable:
A working technical specification describing all components, APIs, data models, and workflows needed to implement this LAN YouTube music control system."

## Execution Flow (main)

```
1. Parse user description from Input
   → If empty: ERROR "No feature description provided"
2. Extract key concepts from description
   → Identify: actors, actions, data, constraints
3. For each unclear aspect:
   → Mark with [NEEDS CLARIFICATION: specific question]
4. Fill User Scenarios & Testing section
   → If no clear user flow: ERROR "Cannot determine user scenarios"
5. Generate Functional Requirements
   → Each requirement must be testable
   → Mark ambiguous requirements
6. Identify Key Entities (if data involved)
7. Run Review Checklist
   → If any [NEEDS CLARIFICATION]: WARN "Spec has uncertainties"
   → If implementation details found: ERROR "Remove tech details"
8. Return: SUCCESS (spec ready for planning)
```

---

## ⚡ Quick Guidelines

- ✅ Focus on WHAT users need and WHY
- ❌ Avoid HOW to implement (no tech stack, APIs, code structure)
- 👥 Written for business stakeholders, not developers

### Section Requirements

- **Mandatory sections**: Must be completed for every feature
- **Optional sections**: Include only when relevant to the feature
- When a section doesn't apply, remove it entirely (don't leave as "N/A")

### For AI Generation

When creating this spec from a user prompt:

1. **Mark all ambiguities**: Use [NEEDS CLARIFICATION: specific question] for any assumption you'd need to make
2. **Don't guess**: If the prompt doesn't specify something (e.g., "login system" without auth method), mark it
3. **Think like a tester**: Every vague requirement should fail the "testable and unambiguous" checklist item
4. **Common underspecified areas**:
   - User types and permissions
   - Data retention/deletion policies
   - Performance targets and scale
   - Error handling behaviors
   - Integration requirements
   - Security/compliance needs

---

## Clarifications

### Session 2025-10-04

- Q: What are the specific rate limits for YouTube link submissions to prevent spam? → A: 10 submissions per minute per IP
- Q: What is the data retention policy for played tracks in the database? → A: Retain for 30 days
- Q: What is the maximum number of tracks allowed in the queue at any time? → A: Unlimited
- Q: What is the maximum acceptable latency for adding a YouTube link to the queue (from submission to appearing in UI)? → A: 10 seconds
- Q: If the server restarts unexpectedly, should playback resume automatically? → A: Yes, resume from the last playing track

---

## User Scenarios & Testing _(mandatory)_

### Primary User Story

As a user on the local area network (LAN), I want to submit YouTube music links to a central playlist system so that the group can collaboratively enjoy shared music playback through a connected speaker system, enabling social music experiences without individual device management.

### Acceptance Scenarios

1. **Given** a user is connected to the LAN, **When** they access the web interface, **Then** they can view the current playlist and submit new YouTube links.
2. **Given** a valid YouTube link is submitted, **When** the system processes it, **Then** the track metadata is retrieved and the track is added to the queue with status 'queued'.
3. **Given** the player is idle and there are queued tracks, **When** the system checks for playback, **Then** it automatically starts playing the next track in the queue.
4. **Given** a track is currently playing, **When** a user clicks pause, **Then** playback pauses and all connected clients are notified.
5. **Given** multiple users are connected, **When** the queue is updated, **Then** all clients receive real-time updates via WebSocket.
6. **Given** a track finishes playing, **When** the system detects end of track, **Then** it marks the track as 'played' and starts the next queued track.

### Edge Cases

- What happens when an invalid or non-YouTube URL is submitted? [System should reject and notify user]
- How does the system handle network connectivity issues during metadata fetching? [Retry mechanism or mark as error]
- What if a YouTube video becomes unavailable after being added? [Mark track as error and skip]
- How to handle concurrent submissions from multiple users? [Queue processing should be thread-safe]
- What if the audio player fails to start a track? [Mark as error, log, and proceed to next]
- How does the system behave if the server restarts? [Persist queue and resume playback if possible]

## Requirements _(mandatory)_

### Functional Requirements

- **FR-001**: System MUST provide a web-based interface accessible to all users on the LAN without authentication.
- **FR-002**: System MUST accept YouTube URLs from users and validate them as valid YouTube links.
- **FR-003**: System MUST retrieve track metadata (title, duration, thumbnail) for submitted links.
- **FR-004**: System MUST store tracks in a persistent queue with statuses: queued, playing, played, removed, error.
- **FR-005**: System MUST automatically initiate playback when idle and queued tracks exist.
- **FR-006**: System MUST provide playback controls: play, pause, skip, and remove track from queue.
- **FR-007**: System MUST display current playing track information and progress to all connected users.
- **FR-008**: System MUST maintain a queue list showing track details, requester, and status.
- **FR-009**: System MUST provide real-time updates to all connected clients when queue or playback state changes.
- **FR-010**: System MUST handle playback errors gracefully, marking failed tracks and continuing with next track.
- **FR-011**: System MUST log user actions and IP addresses for security monitoring.
- **FR-012**: System MUST implement basic rate limiting to prevent spam submissions (max 10 submissions per minute per IP).
- **FR-013**: System MUST retain played tracks in the database for 30 days.
- **FR-014**: System MUST allow unlimited tracks in the queue.

### Key Entities _(include if feature involves data)_

- **Track**: Represents a music track with attributes like title, duration, thumbnail URL, YouTube ID, status, requester, timestamps for added/started/ended, and error messages if applicable.
- **Queue**: An ordered collection of tracks waiting to be played or currently playing.
- **User**: Identified by IP address, can submit tracks and control playback; no persistent user accounts required.

---

## Non-Functional Requirements

- Performance: Track addition latency MUST be under 10 seconds.
- Reliability: System MUST resume playback from the last playing track after unexpected server restart.

---

## Review & Acceptance Checklist

_GATE: Automated checks run during main() execution_

### Content Quality

- [ ] No implementation details (languages, frameworks, APIs)
- [ ] Focused on user value and business needs
- [ ] Written for non-technical stakeholders
- [ ] All mandatory sections completed

### Requirement Completeness

- [ ] No [NEEDS CLARIFICATION] markers remain
- [ ] Requirements are testable and unambiguous
- [ ] Success criteria are measurable
- [ ] Scope is clearly bounded
- [ ] Dependencies and assumptions identified

---

## Execution Status

_Updated by main() during processing_

- [x] User description parsed
- [x] Key concepts extracted
- [x] Ambiguities marked
- [x] User scenarios defined
- [x] Requirements generated
- [x] Entities identified
- [x] Review checklist passed

---
