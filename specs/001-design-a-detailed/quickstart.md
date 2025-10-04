# Quick Start Guide: LAN Music Control System

## Prerequisites

### System Requirements

- macOS (for server deployment)
- Modern web browser (Chrome, Firefox, Safari)
- LAN network access

### Software Dependencies

```bash
# Install Homebrew (if not installed)
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install yt-dlp
brew install yt-dlp

# Install mpv
brew install mpv

# Install Go
brew install go

# Install Node.js
brew install node
```

## Project Setup

### 1. Clone Repository

```bash
git clone <repository-url>
cd local-music-player
```

### 2. Backend Setup (Go)

```bash
# Navigate to backend directory (create if needed)
mkdir backend
cd backend

# Initialize Go module
go mod init lan-music-player

# Install dependencies
go get github.com/gofiber/fiber/v2
go get github.com/mattn/go-sqlite3
go get github.com/gorilla/websocket

# Create main.go (see implementation guide)
```

### 3. Frontend Setup (Next.js)

```bash
# Navigate to frontend directory (create if needed)
mkdir frontend
cd frontend

# Initialize Next.js project
npx create-next-app@latest . --typescript --tailwind --eslint --app --src-dir --import-alias "@/*"

# Install additional dependencies
npm install socket.io-client
```

### 4. Database Setup

SQLite database will be created automatically on first run at `data/music.db`

## Running the Application

### Development Mode

#### Terminal 1: Backend

```bash
cd backend
go run main.go
```

Server starts on `http://localhost:8080`

#### Terminal 2: Frontend

```bash
cd frontend
npm run dev
```

Frontend available at `http://localhost:3000`

### Production Mode

#### Backend

```bash
cd backend
go build -o music-server main.go
./music-server
```

#### Frontend

```bash
cd frontend
npm run build
npm start
```

## LAN Deployment

### 1. Configure Server

- Update server to bind to `0.0.0.0:8080`
- Ensure firewall allows port 8080

### 2. Access from LAN

- Find server IP: `ifconfig` or `ipconfig`
- Clients access: `http://<server-ip>:8080`

### 3. Audio Setup

- Connect speakers to MacBook audio output
- Adjust system volume as needed
- Test audio playback

## Testing

### Basic Functionality

1. Open web interface in browser
2. Add a YouTube URL
3. Verify track appears in queue
4. Wait for automatic playback
5. Test controls (play, pause, skip)

### Multiple Clients

1. Open interface on different devices in LAN
2. Add tracks from different clients
3. Verify real-time updates across all clients

### Error Scenarios

1. Try invalid YouTube URL
2. Test network disconnection
3. Verify error handling

## Troubleshooting

### yt-dlp Issues

```bash
# Update yt-dlp
brew upgrade yt-dlp

# Test manually
yt-dlp --dump-json "https://www.youtube.com/watch?v=VIDEO_ID"
```

### mpv Issues

```bash
# Test audio playback
mpv --no-video "https://www.youtube.com/watch?v=VIDEO_ID"
```

### Port Conflicts

- Change port in server configuration
- Kill conflicting processes: `lsof -ti:8080 | xargs kill`

### Database Issues

- Delete `data/music.db` to reset
- Check file permissions

## Development Workflow

### Code Changes

- Backend: Restart Go server after changes
- Frontend: Hot reload enabled
- Database: Schema changes require migration

### Debugging

- Backend logs: Check terminal output
- Frontend: Browser dev tools
- Network: Check WebSocket connections

## Next Steps

- Implement core features following the task breakdown
- Add comprehensive error handling
- Implement rate limiting
- Add admin controls for future features
