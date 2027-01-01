package game_core

import (
	"reflect"
	"sort"
	"testing"
)

// Prepare a controlled world for exploration tests.
func setupExplorationGame(t *testing.T) *GameState {
	t.Helper()

	game := setupTestGame(t)

	game.World.World.Locations = map[string]Location{
		"tavern": {
			Name:        "Tavern",
			Description: "A peaceful tavern.",
			Exits: map[string]string{
				"north": "forest",
			},
			Items: []string{"original_item"},
		},
		"forest": {
			Name:        "Forest",
			Description: "A dark forest.",
			Exits: map[string]string{
				"south": "tavern",
			},
		},
	}

	game.Locations = map[string]*LocationState{
		"tavern": {
			ID:    "tavern",
			Items: []string{"potion", "sword"},
			NPCs: map[string]*NPCState{
				"tavern_merchant_1": {
					ID:      "tavern_merchant_1",
					NpcType: "merchant",
				},
				"tavern_guard_1": {
					ID:      "tavern_guard_1",
					NpcType: "guard",
				},
			},
		},
		"forest": {
			ID:    "forest",
			Items: []string{},
			NPCs:  make(map[string]*NPCState),
		},
	}

	game.Players = map[string]*Player{
		"p1": {
			ID:       "p1",
			Name:     "Qinglian",
			Location: "tavern",
		},
		"p2": {
			ID:       "p2",
			Name:     "Vera",
			Location: "tavern",
		},
		"p3": {
			ID:       "p3",
			Name:     "Kevin",
			Location: "forest",
		},
	}

	return game
}

// 1. Get an existing player.
func TestGetPlayer(t *testing.T) {
	game := setupExplorationGame(t)

	player, err := game.GetPlayer("p1")

	if err != nil {
		t.Fatal(err)
	}

	if player != game.Players["p1"] {
		t.Fatal("incorrect player returned")
	}
}

// 2. Get a nonexistent player.
func TestGetPlayerNotFound(t *testing.T) {
	game := setupExplorationGame(t)

	player, err := game.GetPlayer("unknown")

	if err == nil || player != nil {
		t.Fatal("expected nil player and an error")
	}
}

// 3. Get an existing location.
func TestGetLocation(t *testing.T) {
	game := setupExplorationGame(t)

	location, err := game.GetLocation("tavern")

	if err != nil {
		t.Fatal(err)
	}

	if location != game.Locations["tavern"] {
		t.Fatal("incorrect location returned")
	}
}

// 4. Get a nonexistent location.
func TestGetLocationNotFound(t *testing.T) {
	game := setupExplorationGame(t)

	location, err := game.GetLocation("unknown")

	if err == nil || location != nil {
		t.Fatal("expected nil location and an error")
	}
}

// 5. Get the current location of a player.
func TestGetPlayerLocation(t *testing.T) {
	game := setupExplorationGame(t)

	location, err := game.GetPlayerLocation("p1")

	if err != nil {
		t.Fatal(err)
	}

	if location != game.Locations["tavern"] {
		t.Fatal("incorrect player location")
	}
}

// 6. Move a player successfully.
func TestMovePlayer(t *testing.T) {
	game := setupExplorationGame(t)

	oldLocation, newLocation, err :=
		game.MovePlayer("p1", "north")

	if err != nil {
		t.Fatal(err)
	}

	if oldLocation != "tavern" {
		t.Errorf("incorrect old location: %s", oldLocation)
	}

	if newLocation != "forest" {
		t.Errorf("incorrect new location: %s", newLocation)
	}

	if game.Players["p1"].Location != "forest" {
		t.Fatal("player location was not updated")
	}

	if game.Players["p2"].Location != "tavern" {
		t.Fatal("moving p1 affected p2")
	}
}

// 7. Try to move in an invalid direction.
func TestMoveInvalidDirection(t *testing.T) {
	game := setupExplorationGame(t)

	oldLocation, newLocation, err :=
		game.MovePlayer("p1", "west")

	if err == nil {
		t.Fatal("expected an error")
	}

	if oldLocation != "tavern" || newLocation != "" {
		t.Fatal("incorrect locations returned after failure")
	}

	if game.Players["p1"].Location != "tavern" {
		t.Fatal("player moved despite invalid direction")
	}
}

// 8. Try to move to a nonexistent destination.
func TestMoveInvalidDestination(t *testing.T) {
	game := setupExplorationGame(t)

	game.World.World.Locations["tavern"].Exits["east"] =
		"unknown_location"

	_, _, err := game.MovePlayer("p1", "east")

	if err == nil {
		t.Fatal("expected an error")
	}

	if game.Players["p1"].Location != "tavern" {
		t.Fatal("player moved to an invalid destination")
	}
}

// 9. Try to move a nonexistent player.
func TestMovePlayerNotFound(t *testing.T) {
	game := setupExplorationGame(t)

	oldLocation, newLocation, err :=
		game.MovePlayer("unknown", "north")

	if err == nil {
		t.Fatal("expected an error")
	}

	if oldLocation != "" || newLocation != "" {
		t.Fatal("expected empty locations")
	}
}

// 10. Check room information.
func TestLookRoom(t *testing.T) {
	game := setupExplorationGame(t)

	result, err := game.Look("p1")

	if err != nil {
		t.Fatal(err)
	}

	if result.Room.ID != "tavern" {
		t.Error("incorrect room ID")
	}

	if result.Room.Name != "Tavern" {
		t.Error("incorrect room name")
	}

	if result.Room.Description != "A peaceful tavern." {
		t.Error("incorrect room description")
	}

	expected := map[string]string{
		"north": "forest",
	}

	if !reflect.DeepEqual(result.Room.Exits, expected) {
		t.Error("incorrect room exits")
	}
}

// 11. Check players in the same room.
// The current player must also be included.
func TestLookPlayers(t *testing.T) {
	game := setupExplorationGame(t)

	result, err := game.Look("p1")

	if err != nil {
		t.Fatal(err)
	}

	sort.Strings(result.Players)

	expected := []string{"Qinglian", "Vera"}

	if !reflect.DeepEqual(result.Players, expected) {
		t.Errorf(
			"expected %v, got %v",
			expected, result.Players,
		)
	}
}

// 12. Check current runtime items.
func TestLookItems(t *testing.T) {
	game := setupExplorationGame(t)

	result, err := game.Look("p1")

	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"potion", "sword"}

	if !reflect.DeepEqual(result.Items, expected) {
		t.Errorf(
			"expected %v, got %v",
			expected, result.Items,
		)
	}
}

// 13. Check NPC instance IDs.
func TestLookNPCs(t *testing.T) {
	game := setupExplorationGame(t)

	result, err := game.Look("p1")

	if err != nil {
		t.Fatal(err)
	}

	sort.Strings(result.NPCs)

	expected := []string{
		"tavern_guard_1",
		"tavern_merchant_1",
	}

	if !reflect.DeepEqual(result.NPCs, expected) {
		t.Errorf(
			"expected %v, got %v",
			expected, result.NPCs,
		)
	}
}

// 14. Check that LookResult is independent
// from the original game data.
func TestLookIndependence(t *testing.T) {
	game := setupExplorationGame(t)

	result, err := game.Look("p1")

	if err != nil {
		t.Fatal(err)
	}

	result.Items[0] = "modified_item"
	result.Room.Exits["north"] = "modified_location"

	if game.Locations["tavern"].Items[0] != "potion" {
		t.Fatal("LookResult modified runtime items")
	}

	if game.World.World.Locations["tavern"].Exits["north"] != "forest" {
		t.Fatal("LookResult modified static exits")
	}
}

// 15. Try to look with a nonexistent player.
func TestLookPlayerNotFound(t *testing.T) {
	game := setupExplorationGame(t)

	result, err := game.Look("unknown")

	if err == nil || result != nil {
		t.Fatal("expected nil LookResult and an error")
	}
}

// 16. Check Look after moving to another room.
func TestLookAfterMove(t *testing.T) {
	game := setupExplorationGame(t)

	_, _, err := game.MovePlayer("p1", "north")

	if err != nil {
		t.Fatal(err)
	}

	result, err := game.Look("p1")

	if err != nil {
		t.Fatal(err)
	}

	if result.Room.ID != "forest" {
		t.Fatal("Look returned the previous room")
	}

	sort.Strings(result.Players)

	expected := []string{"Kevin", "Qinglian"}

	if !reflect.DeepEqual(result.Players, expected) {
		t.Errorf(
			"expected %v, got %v",
			expected, result.Players,
		)
	}

	if len(result.Items) != 0 {
		t.Error("forest should have no items")
	}

	if len(result.NPCs) != 0 {
		t.Error("forest should have no NPCs")
	}
}
