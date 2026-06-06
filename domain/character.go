package domain

// PlayerArchetype defines the behavior, mass, and base logic of a unit.
type PlayerArchetype string

const (
	ArchetypeForward PlayerArchetype = "FORWARD"
	ArchetypeBack    PlayerArchetype = "BACK"
)

// Unit represents a rugby player on the pitch.
type Unit struct {
	ID           string          `json:"id"`
	TeamID       string          `json:"team_id"`
	Archetype    PlayerArchetype `json:"archetype"`
	Position     Vector2D        `json:"position"`
	Velocity     Vector2D        `json:"velocity"`
	Mass         float64         `json:"mass"`
	TackleRating float64         `json:"tackle_rating"`
	Radius       float64         `json:"radius"` // Defensive aura and collision bounds
}

type Ball struct {
	Position Vector2D `json:"position"`
	ParentID string   `json:"parent_id"` // Empty string if the ball is loose/in-flight
}

// SharedHeat manages the volatile heat economy (stronger players increase heat, higher heat leads to instability from crowd pressure).
type SharedHeat struct {
	Heat               float64 `json:"heat"`
	StabilityThreshold float64 `json:"stability_threshold"`
}
