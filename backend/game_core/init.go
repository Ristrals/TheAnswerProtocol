package game_core

import "fmt"

func NewGame(world *WorldData) (*GameState, error) {
	if world == nil {
		return nil, fmt.Errorf("world doesn't exist")
	}

	var game GameState
	game.World = world
	game.Players = make(map[string]*Player)
	game.initializeLocations()

	err := game.initializeNPCs()
	if err != nil {
		return nil, err
	}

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

func (game *GameState) initializeLocations() {
	game.Locations = make(map[string]*LocationState)

	for locationID, location := range game.World.World.Locations {
		var state LocationState
		state.ID = locationID
		state.Items = make([]string, len(location.Items))
		copy(state.Items, location.Items)
		state.NPCs = make(map[string]*NPCState)
		game.Locations[locationID] = &state
	}
}

func (game *GameState) initializeNPCs() error {
	for locationID, location := range game.World.World.Locations {
		for _, spawn := range location.Spawns {
			template, ok := game.World.Npcs[spawn.NpcType]
			if !ok {
				return fmt.Errorf("NPC type %s doesn't exist", spawn.NpcType)
			}
			for i := 0; i < spawn.Count; i++ {
				var npc NPCState

				npc.ID = fmt.Sprintf("%s_%s_%d", locationID, spawn.NpcType, i+1)
				npc.NpcType = spawn.NpcType
				npc.Stats = template.Stats
				npc.MaxHP = template.Stats.HP
				npc.Defeated = false

				game.Locations[locationID].NPCs[npc.ID] = &npc
			}
		}
	}
	return nil
}
