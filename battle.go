package main

// MatchConfig maps directly to our initial_state.json schema
type MatchConfig struct {
	MatchID      string       `json:"match_id"`
	MaxSeconds   uint64       `json:"max_seconds"`
	InitialUnits []UnitConfig `json:"initial_units"`
}

type UnitConfig struct {
	ID         string     `json:"id"`
	Mass       float64    `json:"mass"`
	Position   Vector2D   `json:"position"`
	Velocity   Vector2D   `json:"velocity"`
	BaseAction ActionType `json:"base_action"`
}
