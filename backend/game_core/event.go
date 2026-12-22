package game_core

type Event struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	EndGame     bool   `yaml:"end_game"`
}
