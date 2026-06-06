package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	// Initialize a match length window capped at 5 seconds max runtime
	resolver := NewBattleResolver(5)

	attacker := &InternalUnit{ID: "tank_01", Mass: 120.0, Position: Vector2D{X: 0, Y: 10}}
	defender := &InternalUnit{ID: "winger_02", Mass: 70.0, Position: Vector2D{X: 10, Y: 10}}

	resolver.Units = append(resolver.Units, attacker, defender)

	// Step 0: Command entities to run across the pitch
	resolver.AssignInitialVector(attacker, 6.0, 0.0, 150)  // Runs straight right for 5s
	resolver.AssignInitialVector(defender, -2.0, 0.0, 150) // Moves left to block paths

	// Execute complete match sequence algorithm
	timelineLogs := resolver.ResolveMatch()

	// Output clean delta-log string representation
	jsonBytes, _ := json.MarshalIndent(timelineLogs, "", "  ")
	fmt.Println(string(jsonBytes))
}
