package game_core

type Location struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Safe        bool              `yaml:"safe"`
	Exits       map[string]string `yaml:"exits"`
	Spawns      []Spawn           `yaml:"spawns"`
	Items       []string          `yaml:"items"`
}

type Spawn struct {
	NpcType string `yaml:"npc_type"`
	Count   int    `yaml:"count"`
}

type LocationState struct {
	ID    string
	Items []string
	NPCs  map[string]*NPCState
}
