package game_core

import "fmt"

func NewGame(world *WorldData) (*GameState, error) {
	if world == nil {
		return nil, fmt.Errorf("world doesn't exist")
	}

	var game GameState
	game.World = world
	game.Players = make(map[string]*Player)
	return &game, nil
}

func (game *GameState) CreatePlayer(
	id string,
	name string,
	classID string,
) (*Player, error) {
	if id == "" {
		return nil, fmt.Errorf("player ID cannot be empty")
	}
	_, ok := game.Players[id]
	if ok {
		return nil, fmt.Errorf("player ID already exists: %s", id)
	}
	if name == "" {
		return nil, fmt.Errorf("player name cannot be empty")
	}
	class, ok := game.World.Classes[classID]
	if !ok {
		return nil, fmt.Errorf("class %s doesn't exist", classID)
	}

	var player Player

	player.ID = id
	player.Name = name
	player.ClassID = classID
	player.Location = game.World.World.StartLocation
	player.Stats = class.Stats
	player.MaxHP = class.Stats.HP
	player.Inventory = make([]string, len(class.StartingItems))
	copy(player.Inventory, class.StartingItems)
	player.EquippedWeapon = ""
	player.EquippedArmor = ""

	game.Players[id] = &player
	return &player, nil
}
