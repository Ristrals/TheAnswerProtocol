package game_core

import (
	"fmt"
	"reflect"
	"testing"
)

// 1. Check that all locations are initialized.
func TestRuntimeLocationCount(t *testing.T) {
	game := setupTestGame(t)

	expected := len(game.World.World.Locations)
	actual := len(game.Locations)

	if actual != expected {
		t.Fatalf("expected %d locations, got %d", expected, actual)
	}

	for id := range game.World.World.Locations {
		state, ok := game.Locations[id]

		if !ok || state == nil {
			t.Fatalf("location %s was not initialized", id)
		}

		if state.ID != id {
			t.Errorf("incorrect location ID: %s", state.ID)
		}
	}
}

// 2. Check that location items are correctly copied.
func TestRuntimeLocationItems(t *testing.T) {
	game := setupTestGame(t)

	for id, location := range game.World.World.Locations {
		state := game.Locations[id]

		if len(state.Items) != len(location.Items) {
			t.Fatalf("incorrect item count in location %s", id)
		}

		for i, item := range location.Items {
			if state.Items[i] != item {
				t.Errorf("incorrect item in location %s", id)
			}
		}
	}
}

// 3. Check that runtime items are independent
// from static world data.
func TestRuntimeLocationItemsIndependence(t *testing.T) {
	game := setupTestGame(t)

	for id, location := range game.World.World.Locations {
		if len(location.Items) == 0 {
			continue
		}

		original := location.Items[0]

		game.Locations[id].Items[0] = "test_item"

		if location.Items[0] != original {
			t.Fatal("runtime modification changed static world data")
		}

		return
	}

	t.Fatal("no location with items found")
}

// 4. Check that every location has an initialized NPC map.
func TestRuntimeNPCMaps(t *testing.T) {
	game := setupTestGame(t)

	for id, location := range game.Locations {
		if location.NPCs == nil {
			t.Errorf("NPC map is nil in location %s", id)
		}
	}
}

// 5. Check that the number of NPCs matches spawn rules.
func TestRuntimeNPCCount(t *testing.T) {
	game := setupTestGame(t)

	for id, location := range game.World.World.Locations {
		expected := 0

		for _, spawn := range location.Spawns {
			expected += spawn.Count
		}

		actual := len(game.Locations[id].NPCs)

		if actual != expected {
			t.Errorf(
				"location %s: expected %d NPCs, got %d",
				id, expected, actual,
			)
		}
	}
}

// 6. Check NPC IDs, types, stats, MaxHP and Defeated.
func TestRuntimeNPCStats(t *testing.T) {
	game := setupTestGame(t)

	for locationID, location := range game.World.World.Locations {
		for _, spawn := range location.Spawns {
			template := game.World.Npcs[spawn.NpcType]

			for i := 0; i < spawn.Count; i++ {
				id := fmt.Sprintf(
					"%s_%s_%d",
					locationID,
					spawn.NpcType,
					i+1,
				)

				npc, ok := game.Locations[locationID].NPCs[id]

				if !ok || npc == nil {
					t.Fatalf("NPC %s was not initialized", id)
				}

				if npc.ID != id {
					t.Errorf("incorrect NPC ID: %s", npc.ID)
				}

				if npc.NpcType != spawn.NpcType {
					t.Errorf("incorrect NPC type for %s", id)
				}

				if !reflect.DeepEqual(npc.Stats, template.Stats) {
					t.Errorf("incorrect initial stats for %s", id)
				}

				if npc.MaxHP != template.Stats.HP {
					t.Errorf("incorrect MaxHP for %s", id)
				}

				if npc.Defeated {
					t.Errorf("NPC %s should not be defeated", id)
				}
			}
		}
	}
}

// 7. Check that NPC instances are independent.
func TestRuntimeNPCIndependence(t *testing.T) {
	game := setupTestGame(t)

	for locationID, location := range game.World.World.Locations {
		if len(location.Spawns) == 0 {
			continue
		}

		// Force two NPCs of the same type to spawn.
		location.Spawns[0].Count = 2

		newGame, err := NewGame(game.World)
		if err != nil {
			t.Fatal(err)
		}

		npcType := location.Spawns[0].NpcType

		id1 := fmt.Sprintf("%s_%s_1", locationID, npcType)
		id2 := fmt.Sprintf("%s_%s_2", locationID, npcType)

		npc1 := newGame.Locations[locationID].NPCs[id1]
		npc2 := newGame.Locations[locationID].NPCs[id2]

		if npc1 == nil || npc2 == nil {
			t.Fatal("NPC instances were not created")
		}

		if npc1 == npc2 {
			t.Fatal("NPC instances share the same pointer")
		}

		originalHP := npc2.Stats.HP
		templateHP := newGame.World.Npcs[npcType].Stats.HP

		npc1.Stats.HP = 0
		npc1.Defeated = true

		if npc2.Stats.HP != originalHP {
			t.Fatal("modifying NPC1 affected NPC2")
		}

		if npc2.Defeated {
			t.Fatal("defeating NPC1 affected NPC2")
		}

		if newGame.World.Npcs[npcType].Stats.HP != templateHP {
			t.Fatal("runtime NPC modified the static template")
		}

		return
	}

	t.Fatal("no NPC spawn found")
}

// 8. Check that an invalid NPC type returns an error.
func TestRuntimeInvalidNPCType(t *testing.T) {
	game := setupTestGame(t)

	for _, location := range game.World.World.Locations {
		if len(location.Spawns) == 0 {
			continue
		}

		location.Spawns[0].NpcType = "__invalid_npc_type__"

		newGame, err := NewGame(game.World)

		if err == nil {
			t.Fatal("expected an error for invalid NPC type")
		}

		if newGame != nil {
			t.Fatal("expected nil GameState after initialization failure")
		}

		return
	}

	t.Fatal("no NPC spawn found")
}
