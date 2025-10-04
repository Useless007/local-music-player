package tests

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"lan-music-player/db"
	"lan-music-player/handlers"
	"lan-music-player/services"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func setupApp() *fiber.App {
	// Initialize database for tests
	if err := db.InitDB(":memory:"); err != nil {
		panic(err)
	}

	// Initialize services
	ytdlpService := services.NewYTDLPService()
	mpvService := services.NewMPVService("/tmp/test_mpv_socket")

	// Initialize handlers
	apiHandler := handlers.NewAPIHandler(ytdlpService, mpvService)

	app := fiber.New()

	// API routes
	api := app.Group("/api")
	api.Post("/queue", apiHandler.PostQueue)
	api.Get("/queue", apiHandler.GetQueue)
	api.Delete("/queue/:id", apiHandler.DeleteQueue)
	api.Post("/control/play", apiHandler.PostControlPlay)
	api.Post("/control/pause", apiHandler.PostControlPause)
	api.Post("/control/skip", apiHandler.PostControlSkip)
	api.Get("/status", apiHandler.GetStatus)
	api.Get("/health", apiHandler.GetHealth)

	return app
}

func TestPostQueue(t *testing.T) {
	app := setupApp()

	reqBody := map[string]string{"url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ"}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/queue", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode) // Should be 201 when implemented

	var response map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&response)
	// Assert response structure when implemented
}

func TestGetQueue(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/api/queue", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented

	var response map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&response)
	// Assert response structure when implemented
}

func TestPostControlPlay(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("POST", "/api/control/play", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented
}

func TestPostControlPause(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("POST", "/api/control/pause", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented
}

func TestPostControlSkip(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("POST", "/api/control/skip", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented
}

func TestDeleteQueue(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("DELETE", "/api/queue/1", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented
}

func TestGetStatus(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/api/status", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented
}

func TestGetHealth(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest("GET", "/api/health", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode) // Should be 200 when implemented

	var response map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&response)
	assert.Equal(t, "healthy", response["status"])
}