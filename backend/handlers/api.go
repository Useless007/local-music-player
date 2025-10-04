package handlers

import (
	"fmt"
	"lan-music-player/db"
	"lan-music-player/models"
	"lan-music-player/services"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// APIHandler handles HTTP API requests
type APIHandler struct {
	YTDLP *services.YTDLPService
	MPV   *services.MPVService
	WS    *WSHandler
}

// NewAPIHandler creates a new API handler
func NewAPIHandler(ytdlp *services.YTDLPService, mpv *services.MPVService, ws *WSHandler) *APIHandler {
	handler := &APIHandler{
		YTDLP: ytdlp,
		MPV:   mpv,
		WS:    ws,
	}
	
	// Set up auto-play callback for when tracks finish
	mpv.SetOnTrackEnd(handler.onTrackCompleted)
	
	return handler
}

// PostQueue handles POST /api/queue
func (h *APIHandler) PostQueue(c *fiber.Ctx) error {
	type Request struct {
		URL string `json:"url"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.URL == "" {
		return c.Status(400).JSON(fiber.Map{"error": "URL is required"})
	}

	// Get client IP
	ip := h.getClientIP(c)

	// Fetch metadata
	info, err := h.YTDLP.FetchMetadata(req.URL)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": fmt.Sprintf("Failed to fetch metadata: %v", err)})
	}

	// Check if track is already active (queued or playing)
	activeTrack, err := db.GetActiveTrackByYoutubeID(info.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": fmt.Sprintf("Failed to check track status: %v", err)})
	}
	if activeTrack != nil {
		return c.Status(409).JSON(fiber.Map{"error": "Track already in queue"})
	}

	// Create track
	track := models.NewTrack(info.ID, req.URL, info.Title, info.Duration, info.Thumbnail, ip)

	// Insert to DB
	if err := db.InsertTrack(track); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": fmt.Sprintf("Failed to save track: %v", err)})
	}

	// Notify queue update
	if h.WS != nil {
		h.WS.BroadcastQueueUpdate()
	}

	// If nothing playing, start playback
	if !h.MPV.IsPlaying() {
		if err := h.startNextTrack(); err != nil {
			// Log but don't fail the request
			fmt.Printf("Failed to start playback: %v\n", err)
		}
	}

	return c.Status(201).JSON(track)
}

// GetQueue handles GET /api/queue
func (h *APIHandler) GetQueue(c *fiber.Ctx) error {
	tracks, err := db.GetQueuedTracks()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch tracks"})
	}

	playing, _ := db.GetCurrentlyPlaying()

	response := fiber.Map{
		"playing": playing,
		"queue":   tracks,
	}

	return c.JSON(response)
}

// PostControlPlay handles POST /api/control/play
func (h *APIHandler) PostControlPlay(c *fiber.Ctx) error {
	log.Printf("PostControlPlay called")
	type Request struct {
		TrackID *int `json:"track_id,omitempty"`
	}

	var req Request
	c.BodyParser(&req)

	log.Printf("TrackID: %v", req.TrackID)

	if req.TrackID != nil {
		// Play specific track
		track, err := db.GetTrackByID(*req.TrackID)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Track not found"})
		}

		if err := h.playTrack(track); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to play track"})
		}
	} else {
		// Resume or play next
		if err := h.startNextTrack(); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to start playback"})
		}
	}
	if h.WS != nil {
		h.WS.BroadcastStatusUpdate()
	}
	return c.JSON(fiber.Map{"status": "playing"})
}

// PostControlPause handles POST /api/control/pause
func (h *APIHandler) PostControlPause(c *fiber.Ctx) error {
	if err := h.MPV.Pause(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to pause"})
	}
	if h.WS != nil {
		h.WS.BroadcastStatusUpdate()
	}
	return c.JSON(fiber.Map{"status": "paused"})
}

// PostControlSkip handles POST /api/control/skip
func (h *APIHandler) PostControlSkip(c *fiber.Ctx) error {
	if err := h.MPV.StopPlayback(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to skip"})
	}

	// Mark current as played and start next
	if err := h.markCurrentAsPlayed(); err != nil {
		fmt.Printf("Failed to mark current as played: %v\n", err)
	}

	if err := h.startNextTrack(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to start next track"})
	}
	if h.WS != nil {
		h.WS.BroadcastQueueUpdate()
		h.WS.BroadcastStatusUpdate()
	}
	return c.JSON(fiber.Map{"status": "skipped"})
}

// DeleteQueue handles DELETE /api/queue/:id
func (h *APIHandler) DeleteQueue(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid track ID"})
	}

	if err := db.DeleteTrack(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete track"})
	}
	if h.WS != nil {
		h.WS.BroadcastQueueUpdate()
	}
	return c.JSON(fiber.Map{"status": "removed"})
}

// GetStatus handles GET /api/status
func (h *APIHandler) GetStatus(c *fiber.Ctx) error {
	playing, err := db.GetCurrentlyPlaying()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to get status"})
	}

	response := fiber.Map{
		"playing": nil,
	}

	if playing != nil {
		position, _ := h.MPV.GetPosition()
		response["playing"] = fiber.Map{
			"id":       playing.ID,
			"title":    playing.Title,
			"progress": position,
			"duration": playing.Duration,
		}
	}

	queue, _ := db.GetQueuedTracks()
	response["queue_length"] = len(queue)

	return c.JSON(response)
}

// GetHealth handles GET /api/health
func (h *APIHandler) GetHealth(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "healthy",
		"uptime": "unknown", // Could track this
		"version": "1.0.0",
	})
}

// Helper functions

func (h *APIHandler) getClientIP(c *fiber.Ctx) string {
	// Try X-Forwarded-For first
	ip := c.Get("X-Forwarded-For")
	if ip == "" {
		ip = c.Get("X-Real-IP")
	}
	if ip == "" {
		ip, _, _ = net.SplitHostPort(c.Context().RemoteAddr().String())
	}
	return ip
}

func (h *APIHandler) startNextTrack() error {
	tracks, err := db.GetQueuedTracks()
	if err != nil {
		return err
	}

	if len(tracks) == 0 {
		return fmt.Errorf("no tracks in queue")
	}

	track := tracks[0]
	return h.playTrack(track)
}

func (h *APIHandler) playTrack(track *models.Track) error {
	log.Printf("playTrack called for track ID: %d, URL: %s", track.ID, track.URL)
	// Get stream URL
	streamURL, err := h.YTDLP.GetStreamURL(track.URL)
	if err != nil {
		log.Printf("GetStreamURL failed: %v", err)
		// Mark as error
		db.UpdateTrackStatus(track.ID, models.StatusError, nil, nil, err.Error())
		return err
	}

	log.Printf("Got stream URL: %s", streamURL)
	// Start playback
	if err := h.MPV.Play(streamURL); err != nil {
		log.Printf("MPV.Play failed: %v", err)
		db.UpdateTrackStatus(track.ID, models.StatusError, nil, nil, err.Error())
		return err
	}

	// Update status
	now := time.Now()
	db.UpdateTrackStatus(track.ID, models.StatusPlaying, &now, nil, "")

	if h.WS != nil {
		h.WS.BroadcastStatusUpdate()
	}

	return nil
}

func (h *APIHandler) markCurrentAsPlayed() error {
	playing, err := db.GetCurrentlyPlaying()
	if err != nil {
		return err
	}

	if playing != nil {
		now := time.Now()
		db.UpdateTrackStatus(playing.ID, models.StatusPlayed, playing.StartedAt, &now, "")
	}

	return nil
}

// onTrackCompleted is called when a track finishes playing
func (h *APIHandler) onTrackCompleted() {
	log.Printf("Track completed, starting next track...")
	
	// Mark current track as played
	if err := h.markCurrentAsPlayed(); err != nil {
		log.Printf("Failed to mark current track as played: %v", err)
	}
	
	// Start next track automatically
	if err := h.startNextTrack(); err != nil {
		log.Printf("No more tracks to play: %v", err)
	}
	
	// Broadcast updates
	if h.WS != nil {
		h.WS.BroadcastQueueUpdate()
		h.WS.BroadcastStatusUpdate()
	}
}