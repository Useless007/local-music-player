package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"lan-music-player/models"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB initializes the database connection and creates tables
func InitDB(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Create tables
	if err = createTables(); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	// Run migrations
	if err = runMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create indexes
	if err = createIndexes(); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// createTables creates the necessary database tables
func createTables() error {
	trackTable := `
	CREATE TABLE IF NOT EXISTS tracks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		youtube_id TEXT NOT NULL,
		url TEXT NOT NULL,
		title TEXT NOT NULL,
		duration INTEGER NOT NULL,
		thumbnail TEXT,
		requested_by TEXT NOT NULL,
		status TEXT NOT NULL CHECK (status IN ('queued', 'playing', 'played', 'removed', 'error')),
		added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		started_at DATETIME,
		ended_at DATETIME,
		error_msg TEXT
	)`

	_, err := DB.Exec(trackTable)
	return err
}

// createIndexes creates database indexes for performance
func createIndexes() error {
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_tracks_status ON tracks(status)`,
		`CREATE INDEX IF NOT EXISTS idx_tracks_added_at ON tracks(added_at)`,
		`CREATE INDEX IF NOT EXISTS idx_tracks_youtube_id ON tracks(youtube_id)`,
	}

	for _, idx := range indexes {
		if _, err := DB.Exec(idx); err != nil {
			return err
		}
	}

	return nil
}

// runMigrations handles database schema migrations
func runMigrations() error {
	// Migration 1: Remove UNIQUE constraint from youtube_id
	// Check if the old table with UNIQUE constraint exists
	var tableInfo string
	err := DB.QueryRow("SELECT sql FROM sqlite_master WHERE type='table' AND name='tracks'").Scan(&tableInfo)
	if err != nil {
		// Table doesn't exist yet, no migration needed
		return nil
	}

	// If the table contains UNIQUE constraint on youtube_id, we need to migrate
	if strings.Contains(tableInfo, "youtube_id TEXT NOT NULL UNIQUE") {
		// Create new table without UNIQUE constraint
		newTableSQL := `
		CREATE TABLE tracks_new (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			youtube_id TEXT NOT NULL,
			url TEXT NOT NULL,
			title TEXT NOT NULL,
			duration INTEGER NOT NULL,
			thumbnail TEXT,
			requested_by TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('queued', 'playing', 'played', 'removed', 'error')),
			added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			started_at DATETIME,
			ended_at DATETIME,
			error_msg TEXT
		)`

		// Execute migration
		if _, err := DB.Exec(newTableSQL); err != nil {
			return err
		}

		// Copy data from old table to new table
		if _, err := DB.Exec(`INSERT INTO tracks_new SELECT * FROM tracks`); err != nil {
			return err
		}

		// Drop old table
		if _, err := DB.Exec(`DROP TABLE tracks`); err != nil {
			return err
		}

		// Rename new table
		if _, err := DB.Exec(`ALTER TABLE tracks_new RENAME TO tracks`); err != nil {
			return err
		}
	}

	return nil
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// InsertTrack inserts a new track into the database
func InsertTrack(track *models.Track) error {
	query := `
		INSERT INTO tracks (youtube_id, url, title, duration, thumbnail, requested_by, status, added_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := DB.Exec(query,
		track.YoutubeID, track.URL, track.Title, track.Duration,
		track.Thumbnail, track.RequestedBy, track.Status, track.AddedAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	track.ID = int(id)
	return nil
}

// GetTrackByID retrieves a track by ID
func GetTrackByID(id int) (*models.Track, error) {
	query := `SELECT id, youtube_id, url, title, duration, thumbnail, requested_by, status, added_at, started_at, ended_at, error_msg FROM tracks WHERE id = ?`

	track := &models.Track{}
	var startedAt, endedAt sql.NullTime
	var errorMsg sql.NullString

	err := DB.QueryRow(query, id).Scan(
		&track.ID, &track.YoutubeID, &track.URL, &track.Title, &track.Duration,
		&track.Thumbnail, &track.RequestedBy, &track.Status, &track.AddedAt,
		&startedAt, &endedAt, &errorMsg)

	if err != nil {
		return nil, err
	}

	if startedAt.Valid {
		track.StartedAt = &startedAt.Time
	}
	if endedAt.Valid {
		track.EndedAt = &endedAt.Time
	}
	if errorMsg.Valid {
		track.ErrorMsg = errorMsg.String
	}

	return track, nil
}

// GetActiveTrackByYoutubeID checks if a track exists with queued or playing status
func GetActiveTrackByYoutubeID(youtubeID string) (*models.Track, error) {
	query := `SELECT id, youtube_id, url, title, duration, thumbnail, requested_by, status, added_at, started_at, ended_at, error_msg FROM tracks WHERE youtube_id = ? AND status IN ('queued', 'playing') LIMIT 1`

	track := &models.Track{}
	var startedAt, endedAt sql.NullTime
	var errorMsg sql.NullString

	err := DB.QueryRow(query, youtubeID).Scan(
		&track.ID, &track.YoutubeID, &track.URL, &track.Title, &track.Duration,
		&track.Thumbnail, &track.RequestedBy, &track.Status, &track.AddedAt,
		&startedAt, &endedAt, &errorMsg)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No active track with this youtube_id
		}
		return nil, err
	}

	if startedAt.Valid {
		track.StartedAt = &startedAt.Time
	}
	if endedAt.Valid {
		track.EndedAt = &endedAt.Time
	}
	if errorMsg.Valid {
		track.ErrorMsg = errorMsg.String
	}

	return track, nil
}// GetQueuedTracks retrieves all queued tracks ordered by added_at
func GetQueuedTracks() ([]*models.Track, error) {
	query := `SELECT id, youtube_id, url, title, duration, thumbnail, requested_by, status, added_at, started_at, ended_at, error_msg FROM tracks WHERE status = 'queued' ORDER BY added_at ASC`

	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tracks []*models.Track
	for rows.Next() {
		track := &models.Track{}
		var startedAt, endedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&track.ID, &track.YoutubeID, &track.URL, &track.Title, &track.Duration,
			&track.Thumbnail, &track.RequestedBy, &track.Status, &track.AddedAt,
			&startedAt, &endedAt, &errorMsg)
		if err != nil {
			return nil, err
		}

		if startedAt.Valid {
			track.StartedAt = &startedAt.Time
		}
		if endedAt.Valid {
			track.EndedAt = &endedAt.Time
		}
		if errorMsg.Valid {
			track.ErrorMsg = errorMsg.String
		}

		tracks = append(tracks, track)
	}

	return tracks, nil
}

// GetAllTracks retrieves all tracks
func GetAllTracks() ([]*models.Track, error) {
	query := `SELECT id, youtube_id, url, title, duration, thumbnail, requested_by, status, added_at, started_at, ended_at, error_msg FROM tracks ORDER BY added_at DESC`

	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tracks []*models.Track
	for rows.Next() {
		track := &models.Track{}
		var startedAt, endedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&track.ID, &track.YoutubeID, &track.URL, &track.Title, &track.Duration,
			&track.Thumbnail, &track.RequestedBy, &track.Status, &track.AddedAt,
			&startedAt, &endedAt, &errorMsg)
		if err != nil {
			return nil, err
		}

		if startedAt.Valid {
			track.StartedAt = &startedAt.Time
		}
		if endedAt.Valid {
			track.EndedAt = &endedAt.Time
		}
		if errorMsg.Valid {
			track.ErrorMsg = errorMsg.String
		}

		tracks = append(tracks, track)
	}

	return tracks, nil
}

// UpdateTrackStatus updates a track's status and timestamps
func UpdateTrackStatus(id int, status models.TrackStatus, startedAt, endedAt *time.Time, errorMsg string) error {
	query := `UPDATE tracks SET status = ?, started_at = ?, ended_at = ?, error_msg = ? WHERE id = ?`

	_, err := DB.Exec(query, status, startedAt, endedAt, errorMsg, id)
	return err
}

// DeleteTrack removes a track from the database
func DeleteTrack(id int) error {
	query := `DELETE FROM tracks WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// GetCurrentlyPlaying retrieves the currently playing track
func GetCurrentlyPlaying() (*models.Track, error) {
	query := `SELECT id, youtube_id, url, title, duration, thumbnail, requested_by, status, added_at, started_at, ended_at, error_msg FROM tracks WHERE status = 'playing' LIMIT 1`

	track := &models.Track{}
	var startedAt, endedAt sql.NullTime
	var errorMsg sql.NullString

	err := DB.QueryRow(query).Scan(
		&track.ID, &track.YoutubeID, &track.URL, &track.Title, &track.Duration,
		&track.Thumbnail, &track.RequestedBy, &track.Status, &track.AddedAt,
		&startedAt, &endedAt, &errorMsg)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No track playing
		}
		return nil, err
	}

	if startedAt.Valid {
		track.StartedAt = &startedAt.Time
	}
	if endedAt.Valid {
		track.EndedAt = &endedAt.Time
	}
	if errorMsg.Valid {
		track.ErrorMsg = errorMsg.String
	}

	return track, nil
}