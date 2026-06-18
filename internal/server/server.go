package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"survival-server/internal/config"
	"survival-server/world"
	"sync"

	"github.com/gorilla/websocket"
)

// OutboundMessage is the envelope for all server->client messages
type OutboundMessage struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

// PlayerInput represents incoming message from Godot client
type PlayerInput struct {
	Dx       float32 `json:"dx"`
	Dy       float32 `json:"dy"`
	X        float32 `json:"x"`
	Y        float32 `json:"y"`
	Action   string  `json:"action"`
	TargetID string  `json:"target_id"`
	ObjectID string  `json:"object_id"`
}

// PlayerState tracks a connected player
type PlayerState struct {
	ID    string  `json:"id"`
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	Stone int     `json:"stone"`
	Wood  int     `json:"wood"`
}

// GameServer manages the game state and connections
type GameServer struct {
	config            *config.Config
	chunkMgr          *world.ChunkManager
	worldObjects      map[string]*world.ObjectState
	worldState        map[string]*PlayerState
	activeConnections map[string]*websocket.Conn
	stateMutex        sync.Mutex
	upgrader          websocket.Upgrader
}

// NewGameServer creates a new game server instance
func NewGameServer(
	cfg *config.Config,
	chunkMgr *world.ChunkManager,
	worldObjects map[string]*world.ObjectState,
) *GameServer {
	return &GameServer{
		config:            cfg,
		chunkMgr:          chunkMgr,
		worldObjects:      worldObjects,
		worldState:        make(map[string]*PlayerState),
		activeConnections: make(map[string]*websocket.Conn),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// Shutdown gracefully shuts down the server
func (gs *GameServer) Shutdown() {
	gs.stateMutex.Lock()
	defer gs.stateMutex.Unlock()

	for id, conn := range gs.activeConnections {
		fmt.Printf("[shutdown] disconnecting player=%s\n", id)
		conn.Close()
	}
	gs.activeConnections = make(map[string]*websocket.Conn)
	gs.worldState = make(map[string]*PlayerState)
}

// HealthCheck is called by Kubernetes/monitoring systems
func (gs *GameServer) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	gs.stateMutex.Lock()
	playerCount := len(gs.activeConnections)
	gs.stateMutex.Unlock()

	health := map[string]interface{}{
		"status":  "healthy",
		"players": playerCount,
	}

	json.NewEncoder(w).Encode(health)
}
