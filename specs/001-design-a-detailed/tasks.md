## Tasks: LAN Music Control System

**Input**: Design documents from `/specs/001-design-a-detailed/` (plan.md, research.md, data-model.md, contracts/, quickstart.md)

---

Phase ordering and rules applied: Setup → Tests (TDD) → Models → Services → Endpoints → Integration → Polish. [P] marks tasks that can run in parallel (different files, no shared writes).

T001 Setup: Install project dependencies (backend & frontend)

- Files/commands: repo root
- Action: Ensure Go modules installed, Node.js deps installed for frontend
- Commands (agent):
  - backend: `cd backend && go mod tidy`
  - frontend: `cd frontend && npm install`
- Dependencies: none

T002 Setup: Linting & formatting

- Files: `frontend/.eslintrc`, `frontend/.prettierrc` (if present) or create minimal configs
- Action: Add/enable ESLint rules used by the repo; run lint to verify
- Parallel: [P]

T003 [P] Contract tests (one per HTTP contract file)

- Files: `specs/001-design-a-detailed/contracts/http-api.md` → create tests in `tests/contract/`
- Tasks: Create a failing contract test for each endpoint in the contract (POST /queue, GET /queue, POST /control/\*, DELETE /queue/:id, GET /status, GET /health)
- Example test paths:
  - `tests/contract/test_post_queue.go` (or JS in `frontend/tests/contract`) — assert request/response schema
  - `tests/contract/test_get_queue.go`
- Mark: [P] — each contract test file targets different endpoints (different test files)
- Dependencies: T001

T004 [P] Data model tasks from `data-model.md`

- Files: `backend/db/db.go`, `backend/models/track.go`
- Action: Implement Track model and DB schema migration using SQLite as specified in `data-model.md`:
  - Create table `tracks` with fields: id, youtube_id, url, title, duration, thumbnail, requested_by (added_by), status, added_at, started_at, ended_at, error_msg
- Mark: [P]
- Dependencies: T001

T005 [P] Service: yt-dlp metadata/service

- Files: `backend/services/ytdlp.go`
- Action: Implement service that fetches metadata for a YouTube URL and returns youtube_id, title, duration, thumbnail
- Tests: Unit tests mocking external call (or integration marked in quickstart)
- Dependencies: T004

T006 [P] Service: mpv playback controller

- Files: `backend/services/mpv.go`
- Action: Implement mpv subprocess manager, play/pause/skip via IPC and update track status in DB
- Dependencies: T004

T007 Implement WebSocket endpoint

- Files: `backend/handlers/ws.go`, `backend/handlers/api.go`
- Action: Implement `/ws` handler in `handlers/ws.go` to broadcast `queue_updated`, `track_started`, `track_progress`, `track_ended` events in the format defined in `contracts/websocket-api.md`
- Dependencies: T004, T006

T008 TDD: Integration tests for quickstart user flows [P]

- Files: `tests/integration/quickstart_test.go`
- Action: For each scenario in `quickstart.md`, create an integration test that:
  - Starts backend
  - Adds a YouTube URL (POST /api/queue)
  - Waits for status changes via API or WebSocket
  - Asserts the queue and playback lifecycle
- Mark: [P] (scenarios are independent)
- Dependencies: T003, T004, T005, T006, T007

T009 Implement POST /api/queue endpoint (TDD: tests must fail first)

- Files: `backend/handlers/api.go` (or `backend/handlers/queue.go`)
- Action: Validate URL, call ytdlp service, insert Track in DB (status=queued), broadcast WebSocket `queue_updated`, return 201 with created track
- Dependencies: T003, T004, T005

T010 Implement GET /api/queue (list + playing)

- Files: `backend/handlers/api.go`
- Action: Query DB for playing track and queued tracks; return JSON shape in `contracts/http-api.md`
- Dependencies: T004

T011 Implement control endpoints (play, pause, skip)

- Files: `backend/handlers/api.go`
- Action: POST /control/play, /control/pause, /control/skip — integrate with mpv controller; return appropriate JSON
- Dependencies: T006, T009, T010

T012 Implement DELETE /api/queue/:id

- Files: `backend/handlers/api.go`
- Action: Remove or mark track removed, notify WebSocket
- Dependencies: T004, T007

T013 Health & status endpoints

- Files: `backend/handlers/api.go`
- Action: GET /health and GET /status per contracts
- Dependencies: T004

T014 Integration: Connect services to DB & WebSocket

- Files: `backend/main.go`, `backend/handlers/ws.go`, `backend/services/*`
- Action: Wire DB instance to services and handlers; ensure single writer pattern for SQLite and safe connection pooling
- Dependencies: T004, T006, T007

T015 Frontend: Queue UI and WebSocket integration (client)

- Files: `frontend/src/components/Dashboard.tsx`, `frontend/src/app/page.tsx`
- Action: Use `/api/queue` and WebSocket `/ws` to display queue and now playing; TDD approach: write failing frontend tests (if test infra present)
- Note: We already fixed a runtime bug in `Dashboard.tsx` (defensive parsing). Ensure UI handles nulls.
- Dependencies: T009, T010, T007

T016 [P] Unit tests: backend services

- Files: `backend/services/*_test.go`
- Action: Add unit tests for ytdlp and mpv service logic (mock external binaries)
- Dependencies: T005, T006

T017 [P] Integration tests: end-to-end playback scenario

- Files: `tests/playback_test.go`
- Action: Start full stack in test mode; add track; ensure mpv plays; validate DB state transitions
- Dependencies: T008, T014, T015

T018 Polish: Logging, error handling, and rate-limiting

- Files: `backend/handlers/api.go`, `backend/main.go`
- Action: Add request logging, structured error responses, implement per-IP rate limiting (10/min)
- Dependencies: T009..T013

T019 Polish: Documentation & quickstart validation

- Files: `specs/001-design-a-detailed/quickstart.md`, `README.md`
- Action: Update quickstart with commands to run services and test scenarios
- Dependencies: all core tasks

T020 [P] Polish: Unit tests for frontend rendering edge cases

- Files: `frontend/src/components/__tests__/Dashboard.test.tsx`
- Action: Add tests that supply null/empty payloads to the Dashboard and assert no crash
- Dependencies: T015

Execution order notes / dependencies summary

- Setup (T001-T002) must be completed first.
- Write contract tests (T003) before implementing endpoints (T009-T013) per TDD.
- Models (T004) must be in place before services (T005-T006) and endpoints.
- Services (ytdlp/mpv) should be implemented before the control endpoints that call them.
- Frontend changes (T015) depend on backend endpoints and WebSocket availability.

Parallel execution guidance

- Can run in parallel [P]: T003 (contract tests), T004 (model creation), T005 (ytdlp service) — different files
- Can run in parallel [P]: T006 (mpv service) and T016 (unit tests for services) once models exist
- Example parallel run commands (agent):
  - Run T003 and T004 in parallel:
    - `gh workflow run --repo . --ref main --inputs 'task=T003'`
    - `gh workflow run --repo . --ref main --inputs 'task=T004'`

Files created/edited suggestions (for implementer)

- `backend/models/track.go` — Track struct and DB migration
- `backend/db/db.go` — DB open/close, migration code
- `backend/services/ytdlp.go` — metadata fetching
- `backend/services/mpv.go` — mpv controller
- `backend/handlers/api.go` — REST endpoints
- `backend/handlers/ws.go` — WebSocket broadcast
- `frontend/src/components/Dashboard.tsx` — already updated (defensive parsing)

Validation checklist before marking done

- [ ] All contract tests exist and fail initially
- [ ] All model tasks implemented and migrations applied
- [ ] Services pass unit tests
- [ ] Endpoints implemented and pass contract tests
- [ ] Integration quickstart scenarios pass

---

Generated by the tasks generator per `.github/prompts/tasks.prompt.md` using available design docs.

# Tasks: Web-based LAN Music Control System

**Input**: Design documents from `/specs/001-design-a-detailed/`
**Prerequisites**: plan.md (required), research.md, data-model.md, contracts/

## Execution Flow (main)

```
1. Load plan.md from feature directory
   → If not found: ERROR "No implementation plan found"
   → Extract: tech stack, libraries, structure
2. Load optional design documents:
   → data-model.md: Extract entities → model tasks
   → contracts/: Each file → contract test task
   → research.md: Extract decisions → setup tasks
3. Generate tasks by category:
   → Setup: project init, dependencies, linting
   → Tests: contract tests, integration tests
   → Core: models, services, CLI commands
   → Integration: DB, middleware, logging
   → Polish: unit tests, performance, docs
4. Apply task rules:
   → Different files = mark [P] for parallel
   → Same file = sequential (no [P])
   → Tests before implementation (TDD)
5. Number tasks sequentially (T001, T002...)
6. Generate dependency graph
7. Create parallel execution examples
8. Validate task completeness:
   → All contracts have tests?
   → All entities have models?
   → All endpoints implemented?
9. Return: SUCCESS (tasks ready for execution)
```

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

## Path Conventions

- **Web app**: `backend/` for Go code, `frontend/` for Next.js code
- Backend: `backend/` with subdirs models/, services/, handlers/
- Frontend: `frontend/` with components/, pages/, lib/

## Phase 3.1: Setup

- [x] T001 Create project structure (backend/, frontend/, data/ directories)
- [x] T002 Initialize Go backend project with Fiber dependencies in backend/
- [x] T003 Initialize Next.js frontend project in frontend/
- [x] T004 Install system dependencies (yt-dlp, mpv via Homebrew)

## Phase 3.2: Tests First (TDD) ⚠️ MUST COMPLETE BEFORE 3.3

**CRITICAL: These tests MUST be written and MUST FAIL before ANY implementation**

- [x] T005 [P] HTTP API contract tests in backend/tests/api_test.go
- [x] T006 [P] WebSocket contract tests in backend/tests/ws_test.go
- [x] T007 [P] Integration test for add track workflow in backend/tests/integration_test.go
- [x] T008 [P] Integration test for playback control workflow in backend/tests/playback_test.go

## Phase 3.3: Core Implementation (ONLY after tests are failing)

- [x] T009 Track model in backend/models/track.go
- [x] T010 Database layer in backend/db/db.go
- [x] T011 yt-dlp service for metadata fetching in backend/services/ytdlp.go
- [x] T012 mpv playback manager in backend/services/mpv.go
- [ ] T013 HTTP API handlers in backend/handlers/api.go
- [ ] T014 WebSocket handler in backend/handlers/ws.go
- [ ] T015 Main server setup in backend/main.go

## Phase 3.4: Frontend Implementation

- [ ] T016 Dashboard page in frontend/pages/index.tsx
- [ ] T017 [P] AddTrackForm component in frontend/components/AddTrackForm.tsx
- [ ] T018 [P] QueueList component in frontend/components/QueueList.tsx
- [ ] T019 [P] NowPlaying component in frontend/components/NowPlaying.tsx
- [ ] T020 [P] PlayerControls component in frontend/components/PlayerControls.tsx
- [ ] T021 WebSocket provider in frontend/providers/WebSocketProvider.tsx
- [ ] T022 API client library in frontend/lib/api.ts

## Phase 3.5: Integration

- [ ] T023 Connect backend and frontend for end-to-end testing
- [ ] T024 Test full add-playback-remove workflow

## Phase 3.6: Polish

- [ ] T025 [P] Add comprehensive error handling and logging
- [ ] T026 [P] Implement rate limiting per IP
- [ ] T027 [P] Add responsive UI styling with Tailwind
- [ ] T028 [P] Create deployment and run scripts
- [ ] T029 [P] Write user documentation

## Dependencies

- Setup (T001-T004) before everything
- Tests (T005-T008) before implementation (T009-T022)
- T009 (model) before T010 (DB), T013 (handlers)
- T010 (DB) before T011-T012 (services)
- T011-T012 (services) before T013-T014 (handlers)
- T013-T015 (backend core) before T016-T022 (frontend)
- Implementation before integration (T023-T024)
- Integration before polish (T025-T029)

## Parallel Example

```
# Launch T005-T008 together (tests):
Task: "HTTP API contract tests in backend/tests/api_test.go"
Task: "WebSocket contract tests in backend/tests/ws_test.go"
Task: "Integration test for add track workflow in backend/tests/integration_test.go"
Task: "Integration test for playback control workflow in backend/tests/playback_test.go"

# Launch T017-T020 together (frontend components):
Task: "AddTrackForm component in frontend/components/AddTrackForm.tsx"
Task: "QueueList component in frontend/components/QueueList.tsx"
Task: "NowPlaying component in frontend/components/NowPlaying.tsx"
Task: "PlayerControls component in frontend/components/PlayerControls.tsx"
```

## Notes

- [P] tasks = different files, no dependencies
- Verify tests fail before implementing
- Commit after each task
- Avoid: vague tasks, same file conflicts

## Task Generation Rules

_Applied during main() execution_

1. **From Contracts**:
   - http-api.md → T005 contract test
   - websocket-api.md → T006 contract test
   - Endpoints → implementation tasks T013-T014
2. **From Data Model**:
   - tracks entity → T009 model task
   - DB schema → T010 DB layer task
3. **From User Stories**:

   - Add track story → T007 integration test
   - Playback control → T008 integration test
   - Full workflow → T024 validation

4. **Ordering**:
   - Setup → Tests → Models → Services → Handlers → Frontend → Integration → Polish
   - Dependencies block parallel execution

## Validation Checklist

_GATE: Checked by main() before returning_

- [x] All contracts have corresponding tests (T005-T006)
- [x] All entities have model tasks (T009)
- [x] All tests come before implementation
- [x] Parallel tasks truly independent
- [x] Each task specifies exact file path
- [x] No task modifies same file as another [P] task</content>
      <parameter name="filePath">/run/media/useless007/New Volume/GitRepo/local-music-player/specs/001-design-a-detailed/tasks.md
