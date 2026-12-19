package game_core

type Class struct {
	Name            string   `yaml:"name"`
	Title           string   `yaml:"title"`
	Origin          string   `yaml:"origin"`
	Description     string   `yaml:"description"`
	Personality     []string `yaml:"personality"`
	Specialities    []string `yaml:"specialities"`
	SignatureWeapon string   `yaml:"signature_weapon"`
	Stats           Stats    `yaml:"stats"`
	StartingItems   []string `yaml:"starting_items"`
}
