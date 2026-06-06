package domain

import "math"

// Vector2D represents a spatial position or directional force vector.
type Vector2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Add combines two vectors (e.g., applying a tackle force to a player's velocity)
func (v Vector2D) Add(other Vector2D) Vector2D {
	return Vector2D{X: v.X + other.X, Y: v.Y + other.Y}
}

// func (v Vector2D) AddWithInelasticCollision(other Vector2D, ) domain.Vector2D {
// 	totalMass := attacker.Mass + defender.Mass
// 	if totalMass == 0 {
// 		return domain.Vector2D{X: 0, Y: 0}
// 	}

// 	momentumX := (attacker.Mass * attacker.Velocity.X) + (defender.Mass * defender.Velocity.X)
// 	momentumY := (attacker.Mass * attacker.Velocity.Y) + (defender.Mass * defender.Velocity.Y)

// 	newVX := (momentumX / totalMass) * (1.0 - FrictionCoefficient)
// 	newVY := (momentumY / totalMass) * (1.0 - FrictionCoefficient)

// 	return domain.Vector2D{X: newVX, Y: newVY}
// }

// Scale multiplies a vector by a scalar (e.g., slowing a vector down by friction over time)
func (v Vector2D) Scale(scalar float64) Vector2D {
	return Vector2D{X: v.X * scalar, Y: v.Y * scalar}
}

// Distance calculates the Euclidean squared distance to another point (useful for quick proximity checks without the cost of sqrt)
func (v Vector2D) SquaredDistance(other Vector2D) float64 {
	dx := other.X - v.X
	dy := other.Y - v.Y
	return dx*dx + dy*dy
}

// Distance calculates the Euclidean distance to another point (crucial for tackle detection)
func (v Vector2D) Distance(other Vector2D) float64 {
	dx := other.X - v.X
	dy := other.Y - v.Y
	return math.Sqrt(dx*dx + dy*dy)
}
