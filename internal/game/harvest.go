package game

// HarvestResult holds the outcome of a harvest attempt
type HarvestResult struct {
	Success bool
	Killed  bool
	Reward  int
	Message string
}

// PerformHarvest attempts to harvest an object and updates player state
func PerformHarvest(player *Player, object *ObjectState) *HarvestResult {
	result := &HarvestResult{Success: false}

	if object.IsDead {
		result.Message = "object already dead"
		return result
	}

	if !CanReachObject(player, object) {
		result.Message = "out of range"
		return result
	}

	// Damage the object
	object.Health--
	result.Success = true

	if object.Health <= 0 {
		object.IsDead = true
		result.Killed = true

		// Award resources
		switch object.Type {
		case "tree":
			result.Reward = 10
			player.AddResource("wood", 10)
		case "rock":
			result.Reward = 10
			player.AddResource("stone", 10)
		}

		result.Message = "object destroyed"
	} else {
		// Partial harvest
		reward := 1
		switch object.Type {
		case "tree":
			player.AddResource("wood", 1)
		case "rock":
			player.AddResource("stone", 1)
		}
		result.Reward = reward
		result.Message = "object damaged"
	}

	return result
}

// GetObjectHealth returns current health of object
func GetObjectHealth(object *ObjectState) int {
	return object.Health
}

// IsObjectDead checks if object is dead
func IsObjectDead(object *ObjectState) bool {
	return object.IsDead
}
