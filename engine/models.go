package engine

import "rugby_arena/domain"

// WorldSnapshot is the sensory payload fed into a Rugbyman's brain every tick.
type WorldSnapshot struct {
	BallOwnerID  string
	BallPosition domain.Vector2D
	Teammates    []RugbymanSnapshot
	Opponents    []RugbymanSnapshot
}

// RugbymanSnapshot is a stripped down, safe read-only view of another player
type RugbymanSnapshot struct {
	ID        string
	TeamID    string
	Position  domain.Vector2D
	Velocity  domain.Vector2D
	Mass      float64
	Archetype string
}
