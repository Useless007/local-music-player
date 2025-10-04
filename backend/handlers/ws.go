package handlers

import (
	"encoding/json"
	"lan-music-player/db"
	"log"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

// WebSocket message types
const (
	MsgTypeQueueUpdate = "queue_update"
	MsgTypeStatusUpdate = "status_update"
	MsgTypeError = "error"
)

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// WSHub manages WebSocket connections
type WSHub struct {
	clients map[*websocket.Conn]bool
	mu      sync.RWMutex
}

// NewWSHub creates a new WebSocket hub
func NewWSHub() *WSHub {
	return &WSHub{
		clients: make(map[*websocket.Conn]bool),
	}
}

// Register adds a client connection
func (h *WSHub) Register(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[conn] = true
}

// Unregister removes a client connection
func (h *WSHub) Unregister(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, conn)
}

// Broadcast sends a message to all connected clients
func (h *WSHub) Broadcast(msg WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Failed to marshal WS message: %v", err)
		return
	}

	for conn := range h.clients {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Failed to send WS message: %v", err)
			// Remove broken connection
			go h.Unregister(conn)
		}
	}
}

// WSHandler handles WebSocket connections
type WSHandler struct {
	Hub *WSHub
}

// NewWSHandler creates a new WebSocket handler
func NewWSHandler(hub *WSHub) *WSHandler {
	return &WSHandler{
		Hub: hub,
	}
}

// HandleWebSocket upgrades to WebSocket and handles the connection
func (h *WSHandler) HandleWebSocket(c *fiber.Ctx) error {
	// Upgrade to WebSocket
	if websocket.IsWebSocketUpgrade(c) {
		return websocket.New(func(conn *websocket.Conn) {
			h.handleConnection(conn)
		})(c)
	}

	return fiber.ErrUpgradeRequired
}

func (h *WSHandler) handleConnection(conn *websocket.Conn) {
	// Register client
	h.Hub.Register(conn)
	defer h.Hub.Unregister(conn)

	// Send initial state
	h.sendInitialState(conn)

	// Keep connection alive and handle incoming messages
	for {
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming messages if needed
		// For now, we only send updates from server
		_ = messageType
		_ = data
	}
}

// sendInitialState sends the current queue and status to a new client
func (h *WSHandler) sendInitialState(conn *websocket.Conn) {
	// Get current queue
	tracks, err := db.GetAllTracks()
	if err != nil {
		h.sendError(conn, "Failed to get queue")
		return
	}

	// Get current playing track
	playing, err := db.GetCurrentlyPlaying()
	if err != nil {
		h.sendError(conn, "Failed to get status")
		return
	}

	// Send queue update
	queueMsg := WSMessage{
		Type: MsgTypeQueueUpdate,
		Data: map[string]interface{}{
			"queue": tracks,
		},
	}
	h.sendMessage(conn, queueMsg)

	// Send status update
	statusData := map[string]interface{}{
		"playing": nil,
	}

	if playing != nil {
		statusData["playing"] = map[string]interface{}{
			"id":    playing.ID,
			"title": playing.Title,
		}
	}

	statusMsg := WSMessage{
		Type: MsgTypeStatusUpdate,
		Data: statusData,
	}
	h.sendMessage(conn, statusMsg)
}

// BroadcastQueueUpdate broadcasts queue changes to all clients
func (h *WSHandler) BroadcastQueueUpdate() {
	tracks, err := db.GetAllTracks()
	if err != nil {
		log.Printf("Failed to get tracks for broadcast: %v", err)
		return
	}

	msg := WSMessage{
		Type: MsgTypeQueueUpdate,
		Data: map[string]interface{}{
			"queue": tracks,
		},
	}
	h.Hub.Broadcast(msg)
}

// BroadcastStatusUpdate broadcasts status changes to all clients
func (h *WSHandler) BroadcastStatusUpdate() {
	playing, err := db.GetCurrentlyPlaying()
	if err != nil {
		log.Printf("Failed to get playing track for broadcast: %v", err)
		return
	}

	data := map[string]interface{}{
		"playing": nil,
	}

	if playing != nil {
		data["playing"] = map[string]interface{}{
			"id":    playing.ID,
			"title": playing.Title,
		}
	}

	msg := WSMessage{
		Type: MsgTypeStatusUpdate,
		Data: data,
	}
	h.Hub.Broadcast(msg)
}

// sendMessage sends a message to a specific connection
func (h *WSHandler) sendMessage(conn *websocket.Conn, msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Printf("Failed to send message: %v", err)
	}
}

// sendError sends an error message to a specific connection
func (h *WSHandler) sendError(conn *websocket.Conn, errorMsg string) {
	msg := WSMessage{
		Type: MsgTypeError,
		Data: map[string]string{
			"message": errorMsg,
		},
	}
	h.sendMessage(conn, msg)
}

// StartPeriodicUpdates starts a goroutine that periodically broadcasts status updates
func (h *WSHandler) StartPeriodicUpdates() {
	go func() {
		ticker := time.NewTicker(5 * time.Second) // Update every 5 seconds
		defer ticker.Stop()

		for range ticker.C {
			h.BroadcastStatusUpdate()
		}
	}()
}