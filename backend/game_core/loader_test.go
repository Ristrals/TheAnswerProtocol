package game_core

import "testing"

func TestLoadWorld(t *testing.T) {
	world, err := LoadWorld("../../world/world.yaml")
	if err != nil {
		t.Fatalf("World loading failed: %v", err)
	}

	if world == nil {
		t.Fatal("World is nil")
	}

	t.Logf("Start location: %s", world.World.StartLocation)
	t.Logf("Respawn location: %s", world.World.RespawnLocation)
	t.Logf("Number of locations: %d", len(world.World.Locations))
	t.Logf("Number of items: %d", len(world.Items))
	//t.Logf("Items: %+v", world.Items)
	t.Logf("Number of NPCs: %d", len(world.Npcs))
	//t.Logf("NPCs: %+v", world.Npcs)
	t.Logf("Number of quests: %d", len(world.Quests))
	//t.Logf("Quests: %+v", world.Quests)
	t.Logf("Number of classes: %d", len(world.Classes))
	//t.Logf("Classes: %+v", world.Classes)
	t.Logf("Number of events: %d", len(world.Events))
	//t.Logf("Events: %+v", world.Events)
}
