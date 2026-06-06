package main

import (
	"log"
	"math"
)

type Vector2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type ActionType string

const (
	ActionRun     ActionType = "RUN_VECTOR"
	ActionTackled ActionType = "TACKLED"
	ActionTackler ActionType = "TACKLING"
	ActionPass    ActionType = "PASS"
	ActionIdle    ActionType = "IDLE"
)

// GameEvent represents the delta-compressed network package sent ONLY on state alterations
type GameEvent struct {
	Tick          uint64     `json:"tick"`
	ActorID       string     `json:"actor_id"`
	Action        ActionType `json:"action"`
	StartPosition Vector2D   `json:"start_pos"`
	EndPosition   Vector2D   `json:"end_pos"`
	Vector        Vector2D   `json:"vector"`
	DurationTicks uint32     `json:"duration_ticks"`
}

// InternalUnit tracks the high-precision state inside the Go execution loop
type InternalUnit struct {
	ID            string
	Mass          float64
	Position      Vector2D
	Velocity      Vector2D
	CurrentAction ActionType
	// Track when the current vector lifecycle is expected to finish natively
	TargetTick uint64
}

type BattleResolver struct {
	Units       []*InternalUnit
	Timeline    []GameEvent
	CurrentTick uint64
	MaxTicks    uint64
	TimeStep    float64 // e.g., 0.0333 for 30Hz
}

// NewBattleResolver initializes the engine environment
func NewBattleResolver(maxSeconds uint64) *BattleResolver {
	return &BattleResolver{
		Units:       make([]*InternalUnit, 0),
		Timeline:    make([]GameEvent, 0),
		CurrentTick: 0,
		MaxTicks:    maxSeconds * 30, // 30 ticks per second
		TimeStep:    0.033333,
	}
}

// ResolveMatch processes the entire simulation in a microsecond burst
func (r *BattleResolver) ResolveMatch() []GameEvent {
	for r.CurrentTick < r.MaxTicks {

		// 1. Process spatial changes & detect interactions
		r.updateUnitPositions()
		r.checkCollisions()

		// 2. Step the engine clock forward
		r.CurrentTick++
	}
	return r.Timeline
}

// Internal movement update running silently on the server
func (r *BattleResolver) updateUnitPositions() {
	for _, unit := range r.Units {
		if unit.CurrentAction == ActionIdle {
			continue
		}
		// Slices position forward exactly relative to our TimeStep delta
		unit.Position.X += unit.Velocity.X * r.TimeStep
		unit.Position.Y += unit.Velocity.Y * r.TimeStep
	}
}

// Collision matrix checking if overlapping fields demand a vector delta log
func (r *BattleResolver) checkCollisions() {
	// Simple illustrative scenario: Hardcoded check between an attacker and defender
	if len(r.Units) < 2 {
		return
	}

	p1 := r.Units[0] // Attacker
	p2 := r.Units[1] // Defender

	// Distance tracking calculation
	dx := p2.Position.X - p1.Position.X
	dy := p2.Position.Y - p1.Position.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	log.Default().Printf("Tick %d: Distance between %s and %s is %.2f meters", r.CurrentTick, p1.ID, p2.ID, distance)
	// Trigger impact collision if within 1 meter and not already processed
	// if distance Rule 1: STRICT COMPLETION < 1.0 && p1.CurrentAction != ActionTackle {
	// 	r.emitTackleResolution(p1, p2)
	// }
}

func (r *BattleResolver) AssignInitialVector(unit *InternalUnit, vx, vy float64, durationTicks uint32) {
	unit.Velocity = Vector2D{X: vx, Y: vy}
	unit.CurrentAction = ActionRun
	unit.TargetTick = r.CurrentTick + uint64(durationTicks)

	// Calculate absolute endpoint coordinates so client doesn't drift
	endX := unit.Position.X + (vx * (float64(durationTicks) * r.TimeStep))
	endY := unit.Position.Y + (vy * (float64(durationTicks) * r.TimeStep))

	r.Timeline = append(r.Timeline, GameEvent{
		Tick:          r.CurrentTick,
		ActorID:       unit.ID,
		Action:        ActionRun,
		StartPosition: unit.Position,
		EndPosition:   Vector2D{X: endX, Y: endY},
		Vector:        unit.Velocity,
		DurationTicks: durationTicks,
	})
}

func (r *BattleResolver) emitTackleResolution(att, def *InternalUnit) {
	totalMass := att.Mass + def.Mass
	const friction = 0.15
	const stumbleDuration = 15 // 0.5 seconds structural stagger animation

	// Inelastic vector math execution
	newX := ((att.Mass * att.Velocity.X) + (def.Mass * def.Velocity.X)) / totalMass * (1.0 - friction)
	newY := ((att.Mass * att.Velocity.Y) + (def.Mass * def.Velocity.Y)) / totalMass * (1.0 - friction)

	att.Velocity = Vector2D{X: newX, Y: newY}
	att.CurrentAction = ActionTackled
	att.TargetTick = r.CurrentTick + stumbleDuration

	// Stop the defender completely post-impact
	def.Velocity = Vector2D{X: 0, Y: 0}
	def.CurrentAction = ActionIdle

	endX := att.Position.X + (newX * (float64(stumbleDuration) * r.TimeStep))
	endY := att.Position.Y + (newY * (float64(stumbleDuration) * r.TimeStep))

	// Write the vector delta frames to our timeline stream
	r.Timeline = append(r.Timeline, GameEvent{
		Tick:          r.CurrentTick,
		ActorID:       att.ID,
		Action:        ActionTackled,
		StartPosition: att.Position,
		EndPosition:   Vector2D{X: endX, Y: endY},
		Vector:        att.Velocity,
		DurationTicks: stumbleDuration,
	}, GameEvent{
		Tick:          r.CurrentTick,
		ActorID:       def.ID,
		Action:        ActionIdle,
		StartPosition: def.Position,
		EndPosition:   def.Position,
		Vector:        def.Velocity,
		DurationTicks: 0,
	})
}
