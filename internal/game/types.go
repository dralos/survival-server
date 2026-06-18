package game

import "math"

// Constants for game mechanics
const (
	PlayerRadius      = 16.0
	MoveSpeed         = 8.0
	HarvestDistance   = 140.0
	DefaultTreeHealth = 3
	DefaultRockHealth = 5
)

// Vector2 represents a 2D point
type Vector2 struct {
	X, Y float32
}

// Distance calculates euclidean distance between two points
func (v Vector2) Distance(other Vector2) float32 {
	dx := v.X - other.X
	dy := v.Y - other.Y
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

// Player represents an in-game player
type Player struct {
	ID       string
	X, Y     float32
	Stone    int
	Wood     int
	Velocity Vector2
}

// Position returns player's current position as Vector2
func (p *Player) Position() Vector2 {
	return Vector2{p.X, p.Y}
}

// AddResource adds resources to player inventory
func (p *Player) AddResource(resourceType string, amount int) {
	switch resourceType {
	case "stone":
		p.Stone += amount
	case "wood":
		p.Wood += amount
	}
}

// ObjectState represents a world object (tree, rock, etc.)
type ObjectState struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"` // "tree", "rock"
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
	Radius float32 `json:"radius"`
	Health int     `json:"health"`
	IsDead bool    `json:"is_dead"`
}

// Center returns the center point of the object
func (o *ObjectState) Center() Vector2 {
	return Vector2{
		X: o.X + o.Width/2,
		Y: o.Y + o.Height/2,
	}
}

// IsCircular returns true if object uses circular collision (tree)
func (o *ObjectState) IsCircular() bool {
	return o.Type == "tree"
}
