package world

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

// Constants matching your Godot setup
const (
	TileSize       = 32.0                     // Pixels per tile
	ChunkTileSize  = 64                       // 64x64 tiles per chunk
	ChunkPixelSize = TileSize * ChunkTileSize // 2048 pixels
)

type ChunkPos struct {
	X, Y int
}

// GetChunkPos converts float player coordinates to integer chunk coordinates
func GetChunkPos(x, y float32) ChunkPos {
	return ChunkPos{
		X: int(math.Floor(float64(x / ChunkPixelSize))),
		Y: int(math.Floor(float64(y / ChunkPixelSize))),
	}
}

type ObjectState struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"`
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
	Radius float32 `json:"radius"`
	Health int     `json:"health"`
	IsDead bool    `json:"is_dead"`
}

type Chunk struct {
	Position ChunkPos
	Tiles    []uint16
	Objects  map[string]*ObjectState
}

type ChunkManager struct {
	Chunks        map[ChunkPos]*Chunk
	Folder        string
	GlobalObjects map[string]*ObjectState // Reference to main.go's master registry
}

func NewChunkManager(folder string, globalObjectsRegistry map[string]*ObjectState) *ChunkManager {
	// Ensure folder ends with /
	if folder != "" && folder[len(folder)-1] != '/' {
		folder += "/"
	}
	return &ChunkManager{
		Chunks:        make(map[ChunkPos]*Chunk),
		Folder:        folder,
		GlobalObjects: globalObjectsRegistry,
	}
}

// LoadChunk reads the Godot .bin file and spawns interactive objects
func (cm *ChunkManager) LoadChunk(cx, cy int) (*Chunk, error) {
	pos := ChunkPos{cx, cy}
	if chunk, exists := cm.Chunks[pos]; exists {
		return chunk, nil
	}

	filename := fmt.Sprintf("%schunk_%d_%d.bin", cm.Folder, cx, cy)
	data, err := os.ReadFile(filename)
	if err != nil {
		// Chunk file doesn't exist or can't be read - return empty chunk
		return &Chunk{Position: pos, Tiles: make([]uint16, 4096), Objects: make(map[string]*ObjectState)}, nil
	}

	tiles := make([]uint16, 4096)
	chunkObjects := make(map[string]*ObjectState)

	nonZeroCount := 0
	for i := 0; i < 4096; i++ {
		tileID := binary.LittleEndian.Uint16(data[i*2 : (i*2)+2])
		tiles[i] = tileID

		if tileID == 0 {
			continue // Empty/Grass
		}

		nonZeroCount++

		// Calculate position from tile index
		tileX := i % 64               // 0-63
		tileY := i / 64               // 0-63
		gx := cx*64 + tileX           // Global tile X
		gy := cy*64 + tileY           // Global tile Y
		pixelX := float32(gx*32 + 16) // Center of tile
		pixelY := float32(gy*32 + 16)

		var objID string
		var obj *ObjectState

		switch tileID {
		case 1: // Tree
			objID = fmt.Sprintf("tree_%d_%d", gx, gy)
			obj = &ObjectState{
				ID:     objID,
				Type:   "tree",
				X:      pixelX,
				Y:      pixelY,
				Width:  32,
				Height: 32,
				Radius: 16, // Matches your PlayerRadius circle collision logic
				Health: 3,
				IsDead: false,
			}
		case 2: // Rock
			objID = fmt.Sprintf("rock_%d_%d", gx, gy)
			obj = &ObjectState{
				ID:     objID,
				Type:   "rock",
				X:      pixelX,
				Y:      pixelY,
				Width:  32,
				Height: 32,
				Health: 5,
				IsDead: false,
			}
		}

		if obj != nil {
			// If this object was already modified/killed before, pull its persistent state
			if existingObj, tracked := cm.GlobalObjects[objID]; tracked {
				chunkObjects[objID] = existingObj
			} else {
				// Otherwise register it as brand new
				cm.GlobalObjects[objID] = obj
				chunkObjects[objID] = obj
			}
		}
	}

	newChunk := &Chunk{Position: pos, Tiles: tiles, Objects: chunkObjects}
	cm.Chunks[pos] = newChunk
	return newChunk, nil
}

// GetLocalChunks makes sure the 3x3 grid around the player is loaded and returns them
func (cm *ChunkManager) GetLocalChunks(playerX, playerY float32) []*Chunk {
	center := GetChunkPos(playerX, playerY)
	var localChunks []*Chunk

	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			cx := center.X + dx
			cy := center.Y + dy
			// Load dynamically on demand
			chunk, _ := cm.LoadChunk(cx, cy)
			localChunks = append(localChunks, chunk)
		}
	}
	return localChunks
}

// PreLoadChunks pre-loads a grid of chunks around a center coordinate
// Used at startup to populate world objects before clients connect
func (cm *ChunkManager) PreLoadChunks(centerX, centerY int, radius int) {
	for dx := -radius; dx <= radius; dx++ {
		for dy := -radius; dy <= radius; dy++ {
			cx := centerX + dx
			cy := centerY + dy
			cm.LoadChunk(cx, cy)
		}
	}
}
