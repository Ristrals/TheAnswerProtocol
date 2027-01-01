package game_core

import "fmt"

type RoomInfo struct {
	ID          string
	Name        string
	Description string
	Exits       map[string]string
}

type LookResult struct {
	Room    RoomInfo
	Players []string
	Items   []string
	NPCs    []string
}

func (game *GameState) GetPlayer(id string) (*Player, error) {
	player, ok := game.Players[id]
	if !ok {
		return nil, fmt.Errorf("Player %s doesn't exist", id)
	}

	return player, nil
}

func (game *GameState) GetLocation(id string) (*LocationState, error) {
	location, ok := game.Locations[id]
	if !ok {
		return nil, fmt.Errorf("location %s doesn't exist", id)
	}

	return location, nil
}

func (game *GameState) GetPlayerLocation(playerID string) (*LocationState, error) {
	player, err := game.GetPlayer(playerID)
	if err != nil {
		return nil, err
	}

	playerLocation, err := game.GetLocation(player.Location)
	if err != nil {
		return nil, err
	}

	return playerLocation, nil
}

func (game *GameState) MovePlayer(playerID string, direction string) (oldLocation string, newLocation string, err error) {
	player, err := game.GetPlayer(playerID)
	if err != nil {
		return "", "", err
	}

	oldLocation = player.Location

	location, ok := game.World.World.Locations[oldLocation]
	if !ok {
		return oldLocation, "", fmt.Errorf(
			"location %s doesn't exist",
			oldLocation)
	}

	destination, ok := location.Exits[direction]
	if !ok {
		return oldLocation, "", fmt.Errorf(
			"no exit in direstion %s",
			direction)
	}
	_, err = game.GetLocation(destination)
	if err != nil {
		return oldLocation, "", err
	}

	newLocation = destination
	player.Location = newLocation

	return oldLocation, newLocation, nil
}

func (game *GameState) Look(playerID string) (*LookResult, error) {
	player, err := game.GetPlayer(playerID)
	if err != nil {
		return nil, err
	}

	locationID := player.Location
	state, err := game.GetLocation(locationID)
	if err != nil {
		return nil, err
	}

	var roomInfo RoomInfo
	roomInfo.ID = state.ID
	location, ok := game.World.World.Locations[locationID]
	if !ok {
		return nil, fmt.Errorf(
			"location %s doesn't exist",
			locationID)
	}
	roomInfo.Name = location.Name
	roomInfo.Description = location.Description
	roomInfo.Exits = make(map[string]string)
	for direction, destination := range location.Exits {
		roomInfo.Exits[direction] = destination
	}
	var lookResult LookResult
	lookResult.Room = roomInfo

	for _, p := range game.Players {
		if p.Location == locationID {
			lookResult.Players = append(
				lookResult.Players,
				p.Name)
		}
	}

	lookResult.Items = make([]string, len(state.Items))
	copy(lookResult.Items, state.Items)

	for _, NPC := range state.NPCs {
		lookResult.NPCs = append(lookResult.NPCs, NPC.ID)
	}

	return &lookResult, nil
}
