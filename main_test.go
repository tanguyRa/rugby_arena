package main

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestEngineSimulationFromJSON(t *testing.T) {
	// 1. Load the starting game state JSON file
	jsonData, err := os.ReadFile("initial_state.json")
	if err != nil {
		t.Fatalf("Failed to read configuration JSON test fixture: %v", err)
	}

	var config MatchConfig
	err = json.Unmarshal(jsonData, &config)
	if err != nil {
		t.Fatalf("Failed to parse config JSON: %v", err)
	}

	// 2. Initialize the BattleResolver using data from the JSON
	resolver := NewBattleResolver(config.MaxSeconds)

	for _, u := range config.InitialUnits {
		unit := &InternalUnit{
			ID:       u.ID,
			Mass:     u.Mass,
			Position: u.Position,
		}
		resolver.Units = append(resolver.Units, unit)

		// Map their initial directions to our state tracker timeline (5 seconds = 150 ticks)
		resolver.AssignInitialVector(unit, u.Velocity.X, u.Velocity.Y, 150)
	}

	// 3. Execute the full deterministic battle simulation
	timeline := resolver.ResolveMatch()

	// 4. VERIFICATION ASSERTIONS

	// Test A: Check delta-compression efficiency
	// Expected events: 2 initial RUN_VECTOR events + 1 TACKLED event mutation = 3 total events.
	expectedEventCount := 3
	if len(timeline) != expectedEventCount {
		t.Errorf("Delta compression failure. Expected %d logged events, got %d",
			expectedEventCount, len(timeline))
	}

	// Test B: Verify mathematical outcome precision
	// Let's locate the 'TACKLED' event inside our generated timeline logs
	var tackleEvent *GameEvent
	for _, event := range timeline {
		if event.Action == ActionTackled && event.ActorID == "attacker_tank" {
			tackleEvent = &event
			break
		}
	}

	if tackleEvent == nil {
		t.Fatalf("Validation failure: Expected collision event 'TACKLED' was never triggered.")
	}

	// Explicit math check: Given our weights and speeds, post-collision vector X must equal 3.06
	expectedPostTackleX := 3.06
	tolerance := 0.01 // allow tiny floating-point margin

	if math.Abs(tackleEvent.Vector.X-expectedPostTackleX) > tolerance {
		t.Errorf("Physics Regression! Expected post-tackle speed on X to be near %f, but got %f",
			expectedPostTackleX, tackleEvent.Vector.X)
	}

	// Test C: Check that collision tick was calculated exactly at tick 45
	if tackleEvent.Tick != 45 {
		t.Errorf("Temporal drift error! Collision detected at tick %d, expected tick 45", tackleEvent.Tick)
	}
}
