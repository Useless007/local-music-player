package main

import (
	"fmt"
	"lan-music-player/db"
	"lan-music-player/handlers"
	"lan-music-player/services"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Initialize database
	if err := db.InitDB("./music_player.db"); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize services
	ytdlpService := services.NewYTDLPService()
	mpvService := services.NewMPVService("/tmp/lan_music_player_mpv_socket")

	// Initialize WebSocket hub
	wsHub := handlers.NewWSHub()

	// Initialize handlers
	wsHandler := handlers.NewWSHandler(wsHub)
	apiHandler := handlers.NewAPIHandler(ytdlpService, mpvService, wsHandler)

	// Start WebSocket periodic updates
	wsHandler.StartPeriodicUpdates()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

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

	// WebSocket route
	app.Get("/ws", wsHandler.HandleWebSocket)

	// Static files (for frontend)
	app.Static("/", "./frontend/out")

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		fmt.Println("\nShutting down server...")
		if err := app.Shutdown(); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on port %s\n", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}