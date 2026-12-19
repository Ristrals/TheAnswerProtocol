package game_core

type Item struct {
	Name        string    `yaml:"name"`
	Type        string    `yaml:"type"`
	Subtype     string    `yaml:"subtype"`
	Description string    `yaml:"description"`
	Obtainable  bool      `yaml:"obtainable"`
	UsableBy    []string  `yaml:"usable_by"`
	Stats       ItemStats `yaml:"stats"`
}
