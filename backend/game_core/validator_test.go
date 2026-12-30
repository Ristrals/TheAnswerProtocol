package game_core

import "testing"

func TestValidateWorld(t *testing.T) {
	world, err := LoadWorld("../../world/world.yaml")

	if err != nil {
		t.Fatalf("World loading failed: %v", err)
	}

	// Call ValidateWorld
	err = ValidateWorld(world)

	if err != nil {
		t.Fatalf("World validation failed: %v", err)
	}
}
