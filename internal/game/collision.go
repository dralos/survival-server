package game

import "math"

// CheckCollision checks if player collides with any object
func CheckCollision(nextX, nextY float32, objects []*ObjectState) bool {
	for _, obj := range objects {
		if obj.IsDead {
			continue
		}

		if obj.IsCircular() {
			if CheckTreeCollision(nextX, nextY, obj) {
				return true
			}
		} else {
			if CheckRockCollision(nextX, nextY, obj) {
				return true
			}
		}
	}
	return false
}

// CheckRockCollision uses AABB (Axis-Aligned Bounding Box) collision
func CheckRockCollision(nextX, nextY float32, rock *ObjectState) bool {
	return nextX+PlayerRadius > rock.X && nextX-PlayerRadius < rock.X+rock.Width &&
		nextY+PlayerRadius > rock.Y && nextY-PlayerRadius < rock.Y+rock.Height
}

// CheckTreeCollision uses circle-to-circle collision
func CheckTreeCollision(nextX, nextY float32, tree *ObjectState) bool {
	treeCenterX := tree.X + tree.Radius
	treeCenterY := tree.Y + tree.Radius
	dx := nextX - treeCenterX
	dy := nextY - treeCenterY
	distance := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	return distance < PlayerRadius+tree.Radius
}

// CanReachObject checks if player is within harvest distance of object
func CanReachObject(player *Player, object *ObjectState) bool {
	playerPos := player.Position()
	objCenter := object.Center()
	distance := playerPos.Distance(objCenter)
	return distance <= HarvestDistance
}
