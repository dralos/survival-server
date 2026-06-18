package server

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"survival-server/internal/game"
	"survival-server/world"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// HandleWebSocket handles new WebSocket connections from clients
func (gs *GameServer) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := gs.upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("[error] websocket upgrade failed:", err)
		return
	}

	playerID := uuid.New().String()

	gs.stateMutex.Lock()
	gs.worldState[playerID] = &PlayerState{ID: playerID, X: 200.0, Y: 200.0, Stone: 0, Wood: 0}
	gs.activeConnections[playerID] = conn
	gs.stateMutex.Unlock()

	fmt.Printf("[connect] player=%s remote=%s connected\n", playerID, r.RemoteAddr)

	// Send welcome message
	welcomeData, _ := json.Marshal(map[string]string{"id": playerID})
	welcomeEnvelope, _ := json.Marshal(OutboundMessage{
		Type:    "welcome",
		Payload: string(welcomeData),
	})
	conn.WriteMessage(websocket.TextMessage, welcomeEnvelope)

	defer func() {
		gs.stateMutex.Lock()
		delete(gs.worldState, playerID)
		delete(gs.activeConnections, playerID)
		gs.stateMutex.Unlock()
		conn.Close()
		fmt.Printf("[disconnect] player=%s remote=%s disconnected\n", playerID, r.RemoteAddr)
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			fmt.Printf("[disconnect] player=%s read error: %v\n", playerID, err)
			break
		}
		fmt.Printf("[request] player=%s raw=%s\n", playerID, string(message))

		var input PlayerInput
		if err := json.Unmarshal(message, &input); err != nil {
			fmt.Printf("[error] player=%s invalid input JSON: %v\n", playerID, err)
			continue
		}

		gs.stateMutex.Lock()
		p := gs.worldState[playerID]

		switch input.Action {
		case "chunk_request":
			gs.handleChunkRequest(playerID, conn, message)
		case "move":
			gs.handleMove(playerID, p, input)
		case "harvest":
			gs.handleHarvest(playerID, p, input)
		}

		gs.stateMutex.Unlock()
	}
}

// handleChunkRequest sends chunk data to player
func (gs *GameServer) handleChunkRequest(playerID string, conn *websocket.Conn, message []byte) {
	var envelope struct {
		Payload string `json:"payload"`
	}
	if err := json.Unmarshal(message, &envelope); err != nil {
		fmt.Printf("[error] player=%s invalid envelope: %v\n", playerID, err)
		return
	}

	var chunkReq struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	if err := json.Unmarshal([]byte(envelope.Payload), &chunkReq); err != nil {
		fmt.Printf("[error] player=%s invalid chunk coordinates: %v\n", playerID, err)
		return
	}

	fmt.Printf("[request] player=%s action=chunk_request cx=%d cy=%d\n", playerID, chunkReq.X, chunkReq.Y)

	chunk, err := gs.chunkMgr.LoadChunk(chunkReq.X, chunkReq.Y)

	var tilesData []uint16
	if err != nil || chunk == nil {
		tilesData = make([]uint16, 4096)
	} else {
		tilesData = chunk.Tiles
	}

	innerData, _ := json.Marshal(map[string]interface{}{
		"cx":    chunkReq.X,
		"cy":    chunkReq.Y,
		"tiles": tilesData,
	})

	chunkEnvelope, _ := json.Marshal(OutboundMessage{
		Type:    "chunk_data",
		Payload: string(innerData),
	})

	conn.WriteMessage(websocket.TextMessage, chunkEnvelope)
}

// handleMove processes player movement
func (gs *GameServer) handleMove(playerID string, p *PlayerState, input PlayerInput) {
	var nx, ny float32

	if input.X != 0 || input.Y != 0 {
		nx, ny = input.X, input.Y
	} else {
		nx = p.X + (input.Dx * game.MoveSpeed)
		ny = p.Y + (input.Dy * game.MoveSpeed)
	}

	fmt.Printf("[request] player=%s action=move dx=%.2f dy=%.2f current=(%.1f,%.1f)\n", playerID, input.Dx, input.Dy, p.X, p.Y)

	// Get local chunks and check collisions
	localChunks := gs.chunkMgr.GetLocalChunks(nx, ny)
	var objects []*world.ObjectState
	for _, chunk := range localChunks {
		for _, obj := range chunk.Objects {
			objects = append(objects, obj)
		}
	}

	// Check X-axis collision
	if !gs.checkCollision(playerID, nx, p.Y, objects) {
		p.X = nx
	} else {
		fmt.Printf("[blocked] player=%s move blocked on x-axis next=(%.1f,%.1f)\n", playerID, nx, p.Y)
	}

	// Check Y-axis collision
	if !gs.checkCollision(playerID, p.X, ny, objects) {
		p.Y = ny
	} else {
		fmt.Printf("[blocked] player=%s move blocked on y-axis next=(%.1f,%.1f)\n", playerID, p.X, ny)
	}
}

// handleHarvest processes resource harvesting
func (gs *GameServer) handleHarvest(playerID string, p *PlayerState, input PlayerInput) {
	targetID := input.TargetID
	if targetID == "" {
		targetID = input.ObjectID
	}

	fmt.Printf("[request] player=%s action=harvest target=%s\n", playerID, targetID)

	if obj, ok := gs.worldObjects[targetID]; ok && !obj.IsDead {
		objCenterX := obj.X + (obj.Width / 2)
		objCenterY := obj.Y + (obj.Height / 2)
		dist := float32(math.Sqrt(math.Pow(float64(p.X-objCenterX), 2) + math.Pow(float64(p.Y-objCenterY), 2)))

		fmt.Printf("[harvest] player=%s target=%s type=%s dist=%.2f health=%d\n",
			playerID, targetID, obj.Type, dist, obj.Health)

		if dist < game.HarvestDistance {
			obj.Health--
			if obj.Health <= 0 {
				obj.IsDead = true
				fmt.Printf("[harvest] player=%s killed %s id=%s\n", playerID, obj.Type, obj.ID)
				if obj.Type == "tree" {
					p.Wood += 10
				} else {
					p.Stone += 10
				}
			} else {
				fmt.Printf("[harvest] player=%s damaged %s id=%s health=%d\n", playerID, obj.Type, obj.ID, obj.Health)
				if obj.Type == "tree" {
					p.Wood++
				} else {
					p.Stone++
				}
			}
		} else {
			fmt.Printf("[harvest] player=%s target=%s out of range\n", playerID, targetID)
		}
	} else {
		fmt.Printf("[harvest] player=%s target=%s not found or dead\n", playerID, targetID)
	}
}

// checkCollision checks if position collides with any object
func (gs *GameServer) checkCollision(playerID string, nextX, nextY float32, objects []*world.ObjectState) bool {
	for _, obj := range objects {
		if obj.IsDead {
			continue
		}

		if obj.Type == "rock" {
			if nextX+game.PlayerRadius > obj.X && nextX-game.PlayerRadius < obj.X+obj.Width &&
				nextY+game.PlayerRadius > obj.Y && nextY-game.PlayerRadius < obj.Y+obj.Height {
				fmt.Printf("[collision] player=%s hit rock id=%s next=(%.1f,%.1f)\n",
					playerID, obj.ID, nextX, nextY)
				return true
			}
		} else if obj.Type == "tree" {
			treeCenterX := obj.X + obj.Radius
			treeCenterY := obj.Y + obj.Radius
			dx := nextX - treeCenterX
			dy := nextY - treeCenterY
			if math.Sqrt(float64(dx*dx+dy*dy)) < float64(game.PlayerRadius+obj.Radius) {
				fmt.Printf("[collision] player=%s hit tree id=%s next=(%.1f,%.1f)\n",
					playerID, obj.ID, nextX, nextY)
				return true
			}
		}
	}
	return false
}
