package server

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

// StartBroadcastLoop sends world state to all connected players
func (gs *GameServer) StartBroadcastLoop() {
	ticker := time.NewTicker(time.Duration(1000/gs.config.Server.TickRate) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		gs.broadcastWorldUpdate()
	}
}

// broadcastWorldUpdate sends current game state to all players
func (gs *GameServer) broadcastWorldUpdate() {
	gs.stateMutex.Lock()
	defer gs.stateMutex.Unlock()

	// Pack the inner live environmental values
	innerData, _ := json.Marshal(map[string]interface{}{
		"players": gs.worldState,
		"objects": gs.worldObjects,
	})

	// Nest in OutboundMessage envelope
	broadcastEnvelope, _ := json.Marshal(OutboundMessage{
		Type:    "world_update",
		Payload: string(innerData),
	})

	// Send to all connected players
	for playerID, conn := range gs.activeConnections {
		err := conn.WriteMessage(websocket.TextMessage, broadcastEnvelope)
		if err != nil {
			fmt.Printf("[broadcast] failed to send to player=%s: %v\n", playerID, err)
		}
	}
}

// SendToPlayer sends a specific message to a player
func (gs *GameServer) SendToPlayer(playerID string, msgType string, payload interface{}) error {
	gs.stateMutex.Lock()
	conn, exists := gs.activeConnections[playerID]
	gs.stateMutex.Unlock()

	if !exists {
		return fmt.Errorf("player not connected")
	}

	payloadJSON, _ := json.Marshal(payload)
	envelope, _ := json.Marshal(OutboundMessage{
		Type:    msgType,
		Payload: string(payloadJSON),
	})

	return conn.WriteMessage(websocket.TextMessage, envelope)
}
