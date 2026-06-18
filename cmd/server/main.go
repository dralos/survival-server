package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"survival-server/internal/config"
	"survival-server/internal/server"
	"survival-server/world"
	"syscall"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize chunk manager
	worldObjects := make(map[string]*world.ObjectState)
	chunkMgr := world.NewChunkManager(cfg.World.ChunksFolder, worldObjects)

	// Initialize game server
	gameServer := server.NewGameServer(cfg, chunkMgr, worldObjects)

	// Pre-load chunks to populate world objects (trees, rocks, etc)
	log.Println("📦 Pre-loading world chunks...")
	chunkMgr.PreLoadChunks(0, 0, 1) // Load only chunks that exist: (0,0), (1,0), (0,1), etc
	log.Printf("✓ Loaded %d objects from chunks\n", len(worldObjects))

	// Start WebSocket server in goroutine
	go func() {
		log.Printf("🚀 Starting Survival Server on %s:%d", cfg.Server.Host, cfg.Server.Port)
		addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

		http.HandleFunc("/ws", gameServer.HandleWebSocket)
		http.HandleFunc("/health", gameServer.HealthCheck)

		if err := http.ListenAndServe(addr, nil); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Start broadcast loop
	go gameServer.StartBroadcastLoop()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	log.Printf("Received signal: %v. Shutting down...", sig)
	gameServer.Shutdown()
	log.Println("Server stopped.")
}
