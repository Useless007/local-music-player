package models

import (
	"time"
)

// TrackStatus represents the status of a track
type TrackStatus string

const (
	StatusQueued  TrackStatus = "queued"
	StatusPlaying TrackStatus = "playing"
	StatusPlayed  TrackStatus = "played"
	StatusRemoved TrackStatus = "removed"
	StatusError   TrackStatus = "error"
)

// Track represents a music track in the queue
type Track struct {
	ID           int         `json:"id" db:"id"`
	YoutubeID    string      `json:"youtube_id" db:"youtube_id"`
	URL          string      `json:"url" db:"url"`
	Title        string      `json:"title" db:"title"`
	Duration     int         `json:"duration" db:"duration"` // seconds
	Thumbnail    string      `json:"thumbnail" db:"thumbnail"`
	RequestedBy  string      `json:"requested_by" db:"requested_by"` // IP address
	Status       TrackStatus `json:"status" db:"status"`
	AddedAt      time.Time   `json:"added_at" db:"added_at"`
	StartedAt    *time.Time  `json:"started_at,omitempty" db:"started_at"`
	EndedAt      *time.Time  `json:"ended_at,omitempty" db:"ended_at"`
	ErrorMsg     string      `json:"error_msg,omitempty" db:"error_msg"`
}

// IsValidStatus checks if the status is valid
func (t *Track) IsValidStatus() bool {
	switch t.Status {
	case StatusQueued, StatusPlaying, StatusPlayed, StatusRemoved, StatusError:
		return true
	default:
		return false
	}
}

// NewTrack creates a new track with default values
func NewTrack(youtubeID, url, title string, duration int, thumbnail, requestedBy string) *Track {
	return &Track{
		YoutubeID:   youtubeID,
		URL:         url,
		Title:       title,
		Duration:    duration,
		Thumbnail:   thumbnail,
		RequestedBy: requestedBy,
		Status:      StatusQueued,
		AddedAt:     time.Now(),
	}
}