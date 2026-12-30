
package game_core

import "testing"

// Load a valid world and initialize the game for testing.
func setupTestGame(t *testing.T) *GameState {
	t.Helper()

	world, err := LoadWorld("../../world/world.yaml")
	if err != nil {
		t.Fatalf("world loading failed: %v", err)
	}

	game, err := NewGame(world)
	if err != nil {
		t.Fatalf("game initialization failed: %v", err)
	}

	if game == nil {
		t.Fatal("game is nil")
	}

	return game
}

// Test game initialization.
func TestNewGame(t *testing.T) {
	game := setupTestGame(t)

	if game.World == nil {
		t.Fatal("world data is nil")
	}

	if game.Players == nil {
		t.Fatal("players map is not initialized")
	}

	if len(game.Players) != 0 {
		t.Fatal("new game should have no players")
	}
}

// Test initialization with invalid world data.
func TestNewGameNilWorld(t *testing.T) {
	game, err := NewGame(nil)

	if err == nil || game != nil {
		t.Fatal("NewGame should reject nil world data")
	}
}

// Test player initialization and registration.
func TestCreatePlayer(t *testing.T) {
	game := setupTestGame(t)

	player, err := game.CreatePlayer("p001", "Jun", "bard")
	if err != nil {
		t.Fatalf("player creation failed: %v", err)
	}

	if player == nil {
		t.Fatal("player is nil")
	}

	class := game.World.Classes["bard"]

	if player.ID != "p001" {
		t.Fatal("incorrect player ID")
	}

	if player.Name != "Jun" {
		t.Fatal("incorrect player name")
	}

	if player.ClassID != "bard" {
		t.Fatal("incorrect player class")
	}

	if player.Location != game.World.World.StartLocation {
		t.Fatal("incorrect starting location")
	}

	if player.Stats != class.Stats {
		t.Fatal("incorrect player stats")
	}

	if player.MaxHP != class.Stats.HP {
		t.Fatal("incorrect maximum HP")
	}

	if len(player.Inventory) != len(class.StartingItems) {
		t.Fatal("incorrect starting inventory")
	}

	for i, itemID := range class.StartingItems {
		if player.Inventory[i] != itemID {
			t.Fatal("incorrect starting item")
		}
	}

	if len(game.Players) != 1 {
		t.Fatal("incorrect number of players")
	}

	if game.Players["p001"] != player {
		t.Fatal("player registration failed")
	}
}

// Test duplicate player ID.
func TestDuplicatePlayerID(t *testing.T) {
	game := setupTestGame(t)

	first, err := game.CreatePlayer("p001", "Jun", "bard")
	if err != nil {
		t.Fatal(err)
	}

	_, err = game.CreatePlayer("p001", "Kevin", "fighter")
	if err == nil {
		t.Fatal("duplicate player ID was accepted")
	}

	if len(game.Players) != 1 || game.Players["p001"] != first {
		t.Fatal("existing player was modified or replaced")
	}
}

// Test an invalid class.
func TestInvalidClass(t *testing.T) {
	game := setupTestGame(t)

	_, err := game.CreatePlayer("p001", "Jun", "unknown_class")
	if err == nil {
		t.Fatal("invalid class was accepted")
	}

	if len(game.Players) != 0 {
		t.Fatal("invalid player was registered")
	}
}

// Test an empty player ID.
func TestEmptyPlayerID(t *testing.T) {
	game := setupTestGame(t)

	_, err := game.CreatePlayer("", "Jun", "bard")
	if err == nil {
		t.Fatal("empty player ID was accepted")
	}
}

// Test an empty player name.
func TestEmptyPlayerName(t *testing.T) {
	game := setupTestGame(t)

	_, err := game.CreatePlayer("p001", "", "bard")
	if err == nil {
		t.Fatal("empty player name was accepted")
	}
}

// Test independent player stats and inventories.
func TestPlayerIndependence(t *testing.T) {
	game := setupTestGame(t)

	// Prepare non-empty starting items in memory.
	class := game.World.Classes["bard"]
	class.StartingItems = []string{"last_vintage"}
	game.World.Classes["bard"] = class

	p1, err := game.CreatePlayer("p001", "Jun", "bard")
	if err != nil {
		t.Fatal(err)
	}

	p2, err := game.CreatePlayer("p002", "Kevin", "bard")
	if err != nil {
		t.Fatal(err)
	}

	if p1 == nil || p2 == nil {
		t.Fatal("player is nil")
	}

	if p1 == p2 {
		t.Fatal("players share the same object")
	}

	if len(p1.Inventory) != 1 || len(p2.Inventory) != 1 {
		t.Fatal("incorrect inventory initialization")
	}

	// Modify the first player's runtime state.
	p1.Stats.HP -= 20
	p1.Inventory[0] = "last_letter"

	// Check the second player's state.
	if p2.Stats.HP != class.Stats.HP {
		t.Fatal("players share HP")
	}

	if p2.Inventory[0] != "last_vintage" {
		t.Fatal("players share inventory")
	}

	// Check that static world data remains unchanged.
	if game.World.Classes["bard"].Stats != class.Stats {
		t.Fatal("static class stats were modified")
	}

	if game.World.Classes["bard"].StartingItems[0] != "last_vintage" {
		t.Fatal("static starting items were modified")
	}
}
