package game_core

type NPC struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Hostile     bool     `yaml:"hostile"`
	Dialogue    []string `yaml:"dialogue"`
	Stats       Stats    `yaml:"stats"`
	Drops       []string `yaml:"drops"`
}

type NPCState struct {
	ID       string
	NpcType  string
	Stats    Stats
	MaxHP    int
	Defeated bool
}
