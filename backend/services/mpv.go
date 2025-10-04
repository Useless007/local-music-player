package services

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// MPVService manages mpv audio playbook
type MPVService struct {
	socketPath string
	cmd        *exec.Cmd
	conn       net.Conn
	mu         sync.Mutex
	isPlaying  bool
	onTrackEnd func() // Callback when track finishes
	eventReader *bufio.Reader
	stopEventLoop chan bool
}

// MPVResponse represents mpv IPC response
type MPVResponse struct {
	RequestID int         `json:"request_id,omitempty"`
	Error     string      `json:"error,omitempty"`
	Data      interface{} `json:"data,omitempty"`
}

// NewMPVService creates a new MPV service
func NewMPVService(socketPath string) *MPVService {
	return &MPVService{
		socketPath: socketPath,
		stopEventLoop: make(chan bool, 1),
	}
}

// Start launches mpv with IPC server
func (m *MPVService) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	fmt.Printf("Starting mpv with socket: %s\n", m.socketPath)

	if m.cmd != nil && m.cmd.Process != nil {
		return fmt.Errorf("mpv already running")
	}

	// Clean up socket if exists
	os.Remove(m.socketPath)

	// Start mpv with IPC
	m.cmd = exec.Command("mpv",
		"--no-video",
		"--input-ipc-server="+m.socketPath,
		"--idle=yes", // Stay running when no file
		"--msg-level=all=v", // Enable verbose messages for events
	)

	fmt.Println("Starting mpv process...")
	if err := m.cmd.Start(); err != nil {
		fmt.Printf("Failed to start mpv process: %v\n", err)
		return fmt.Errorf("failed to start mpv: %w", err)
	}

	fmt.Printf("MPV process started with PID: %d\n", m.cmd.Process.Pid)

	// Wait for socket to be created
	fmt.Println("Waiting for socket to be created...")
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		if _, err := os.Stat(m.socketPath); err == nil {
			fmt.Printf("Socket file found after %d attempts\n", i+1)
			break
		}
		time.Sleep(100 * time.Millisecond)
		if i == maxRetries-1 {
			fmt.Println("Socket file was not created")
			m.Stop()
			return fmt.Errorf("mpv socket was not created")
		}
	}

	// Check socket permissions
	if info, err := os.Stat(m.socketPath); err == nil {
		fmt.Printf("Socket permissions: %s\n", info.Mode())
	}

	// Connect to IPC socket
	fmt.Println("Connecting to socket...")
	conn, err := net.Dial("unix", m.socketPath)
	if err != nil {
		fmt.Printf("Failed to connect to socket: %v\n", err)
		m.Stop() // Clean up
		return fmt.Errorf("failed to connect to mpv socket: %w", err)
	}

	fmt.Println("Connected to mpv socket successfully")
	m.conn = conn
	m.eventReader = bufio.NewReader(conn)
	
	// Enable observation of end-file events
	observeCmd := map[string]interface{}{
		"command": []interface{}{"observe_property", 1, "eof-reached"},
	}
	if err := m.sendCommand(observeCmd); err != nil {
		fmt.Printf("Warning: Failed to enable end-file observation: %v\n", err)
	}
	
	// Start event monitoring goroutine
	go m.monitorEvents()
	
	return nil
}

// Stop terminates mpv
func (m *MPVService) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Stop event monitoring
	select {
	case m.stopEventLoop <- true:
	default:
	}

	if m.conn != nil {
		m.conn.Close()
		m.conn = nil
	}

	if m.cmd != nil && m.cmd.Process != nil {
		if err := m.cmd.Process.Kill(); err != nil {
			return err
		}
		m.cmd.Wait()
		m.cmd = nil
	}

	os.Remove(m.socketPath)
	m.isPlaying = false
	return nil
}

// ensureStarted ensures mpv is running and connected
func (m *MPVService) ensureStarted() error {
	if m.cmd != nil && m.cmd.Process != nil {
		// Check if process is still running
		if m.conn != nil {
			return nil // Already started and connected
		}
	}

	// Start mpv
	return m.Start()
}
func (m *MPVService) Play(streamURL string) error {
	fmt.Printf("MPV Play called with URL: %s\n", streamURL)
	// Ensure mpv is started
	if err := m.ensureStarted(); err != nil {
		fmt.Printf("ensureStarted failed: %v\n", err)
		return fmt.Errorf("failed to start mpv: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		fmt.Println("MPV connection is nil")
		return fmt.Errorf("mpv not connected")
	}

	fmt.Println("Sending loadfile command to MPV")
	// Send loadfile command
	command := map[string]interface{}{
		"command": []interface{}{"loadfile", streamURL},
	}

	if err := m.sendCommand(command); err != nil {
		fmt.Printf("Failed to send play command: %v\n", err)
		return fmt.Errorf("failed to send play command: %w", err)
	}

	m.isPlaying = true
	fmt.Println("MPV play command sent successfully")
	return nil
}

// Pause toggles pause
func (m *MPVService) Pause() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		return fmt.Errorf("mpv not connected")
	}

	command := map[string]interface{}{
		"command": []interface{}{"cycle", "pause"},
	}

	return m.sendCommand(command)
}

// Stop stops current playback
func (m *MPVService) StopPlayback() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		return fmt.Errorf("mpv not connected")
	}

	command := map[string]interface{}{
		"command": []interface{}{"stop"},
	}

	if err := m.sendCommand(command); err != nil {
		return err
	}

	m.isPlaying = false
	return nil
}

// GetPosition gets current playback position
func (m *MPVService) GetPosition() (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		return 0, fmt.Errorf("mpv not connected")
	}

	command := map[string]interface{}{
		"command": []interface{}{"get_property", "time-pos"},
	}

	response, err := m.sendCommandWithResponse(command)
	if err != nil {
		return 0, err
	}

	if pos, ok := response.Data.(float64); ok {
		return pos, nil
	}

	return 0, fmt.Errorf("invalid position response")
}

// IsPlaying returns if currently playing
func (m *MPVService) IsPlaying() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.isPlaying
}

// sendCommand sends a command without waiting for response
func (m *MPVService) sendCommand(command map[string]interface{}) error {
	data, err := json.Marshal(command)
	if err != nil {
		return err
	}

	data = append(data, '\n')
	_, err = m.conn.Write(data)
	return err
}

// sendCommandWithResponse sends a command and waits for response
func (m *MPVService) sendCommandWithResponse(command map[string]interface{}) (*MPVResponse, error) {
	// For simplicity, just send and try to read response
	// In production, use request_id for correlation
	if err := m.sendCommand(command); err != nil {
		return nil, err
	}

	// Read response
	reader := bufio.NewReader(m.conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	var response MPVResponse
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &response); err != nil {
		return nil, err
	}

	if response.Error != "" {
		return nil, fmt.Errorf("mpv error: %s", response.Error)
	}

	return &response, nil
}

// SetVolume sets volume (0-100)
func (m *MPVService) SetVolume(volume int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		return fmt.Errorf("mpv not connected")
	}

	command := map[string]interface{}{
		"command": []interface{}{"set_property", "volume", volume},
	}

	return m.sendCommand(command)
}

// GetVolume gets current volume
func (m *MPVService) GetVolume() (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.conn == nil {
		return 0, fmt.Errorf("mpv not connected")
	}

	command := map[string]interface{}{
		"command": []interface{}{"get_property", "volume"},
	}

	response, err := m.sendCommandWithResponse(command)
	if err != nil {
		return 0, err
	}

	if vol, ok := response.Data.(float64); ok {
		return int(vol), nil
	}

	return 0, fmt.Errorf("invalid volume response")
}

// SetOnTrackEnd sets the callback for when a track finishes
func (m *MPVService) SetOnTrackEnd(callback func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onTrackEnd = callback
}

// monitorEvents monitors MPV events in a separate goroutine
func (m *MPVService) monitorEvents() {
	fmt.Println("Starting MPV event monitoring...")
	
	for {
		select {
		case <-m.stopEventLoop:
			fmt.Println("Stopping MPV event monitoring")
			return
		default:
			// Read event from MPV
			if m.eventReader != nil {
				line, err := m.eventReader.ReadString('\n')
				if err != nil {
					fmt.Printf("Error reading MPV event: %v\n", err)
					time.Sleep(100 * time.Millisecond)
					continue
				}
				
				m.handleEvent(strings.TrimSpace(line))
			}
			
			time.Sleep(50 * time.Millisecond) // Small delay to prevent busy loop
		}
	}
}

// handleEvent processes MPV events
func (m *MPVService) handleEvent(eventData string) {
	if eventData == "" {
		return
	}
	
	var event map[string]interface{}
	if err := json.Unmarshal([]byte(eventData), &event); err != nil {
		// Not a JSON event, ignore
		return
	}
	
	// Check for event type
	if eventType, ok := event["event"].(string); ok {
		fmt.Printf("MPV Event: %s\n", eventType)
		
		switch eventType {
		case "end-file":
			// Track ended
			reason, _ := event["reason"].(string)
			if reason == "eof" { // End of file (normal completion)
				fmt.Println("Track completed normally")
				m.handleTrackCompletion()
			}
		case "property-change":
			// Property changed (from observe_property)
			property, _ := event["name"].(string)
			if property == "eof-reached" {
				if value, ok := event["data"].(bool); ok && value {
					fmt.Println("EOF reached via property change")
					m.handleTrackCompletion()
				}
			}
		}
		return
	}
	
	// Check for response (has "data" or "error" field)
	if _, hasData := event["data"]; hasData {
		// This is a response to a command, not an event
		return
	}
	if _, hasError := event["error"]; hasError {
		// This is an error response
		return
	}
}

// handleTrackCompletion handles when a track finishes
func (m *MPVService) handleTrackCompletion() {
	m.mu.Lock()
	m.isPlaying = false
	callback := m.onTrackEnd
	m.mu.Unlock()
	
	if callback != nil {
		go callback() // Call in goroutine to avoid blocking
	}
}