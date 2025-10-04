# GitHub Copilot Instructions: LAN Music Control System

## Project Overview

You are helping build a web-based LAN music control system that allows users on the same local network to add YouTube links to a shared playlist and control playback through a central server connected to speakers.

## Architecture

- **Frontend**: Next.js single-page application with real-time UI updates
- **Backend**: Go with Fiber framework handling API requests and WebSocket connections
- **Database**: SQLite for playlist persistence
- **External Tools**: yt-dlp for YouTube metadata/audio streams, mpv for audio playback
- **Communication**: REST API + WebSocket for real-time updates

## Key Components

### Backend (Go)

- HTTP API server with endpoints for queue management and playback control
- WebSocket server for broadcasting state changes
- Database layer for track persistence
- Playback manager with mpv subprocess control
- yt-dlp integration for metadata and stream URLs

### Frontend (Next.js)

- Dashboard with queue display and playback controls
- Form for adding YouTube links
- Real-time updates via WebSocket
- Responsive design for LAN devices

### Data Model

- Tracks table with status lifecycle: queued → playing → played
- IP-based user identification (no authentication)
- 30-day retention for played tracks

## Development Guidelines

### Code Style

- Go: Standard Go conventions, proper error handling
- JavaScript/TypeScript: Consistent with Next.js best practices
- Database: Prepared statements, proper indexing

### Error Handling

- Validate YouTube URLs on input
- Graceful handling of yt-dlp/mpv failures
- User-friendly error messages in UI

### Performance

- Asynchronous operations for metadata fetching
- Efficient WebSocket broadcasting
- Minimal database queries

### Security

- Input validation and sanitization
- Rate limiting per IP address
- LAN-only deployment (no public exposure)

## Implementation Priorities

1. Core queue functionality (add, display, basic playback)
2. Real-time updates via WebSocket
3. Error handling and recovery
4. UI polish and responsiveness
5. Performance optimization

## Common Patterns

- Use goroutines for concurrent operations in Go
- React hooks for state management in Next.js
- WebSocket for push notifications
- SQLite transactions for data consistency

## Testing Approach

- Manual testing for core workflows
- Cross-browser compatibility
- Multiple client synchronization
- Error scenario validation

## File Organization

- `backend/`: Go source code
- `frontend/`: Next.js application
- `data/`: SQLite database file
- `specs/`: Documentation and contracts

Remember to follow the constitution principles: web-first design, API-driven architecture, interactive UI, data persistence, and security basics.
