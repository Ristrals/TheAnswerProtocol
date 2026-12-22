package game_core

type WorldConfig struct {
	StartLocation   string              `yaml:"start_location"`
	RespawnLocation string              `yaml:"respawn_location"`
	Locations       map[string]Location `yaml:"locations"`
}

type WorldData struct {
	World   WorldConfig      `yaml:"world"`
	Items   map[string]Item  `yaml:"items"`
	Npcs    map[string]NPC   `yaml:"npcs"`
	Quests  map[string]Quest `yaml:"quests"`
	Classes map[string]Class `yaml:"classes"`
	Events  map[string]Event `yaml:"events"`
}
