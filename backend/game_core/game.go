package game_core

type GameState struct {
	World   *WorldData
	Players map[string]*Player
}
