package game_core

import (
	"gopkg.in/yaml.v3"
	"os"
)

// LoadWorld reads, parses and validates the world YAML file.
// It returns the validated world data or an error.
func LoadWorld(path string) (*WorldData, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}
	var world WorldData
	err = yaml.Unmarshal(data, &world)

	if err != nil {
		return nil, err
	}

	err = ValidateWorld(&world)

	if err != nil {
		return nil, err
	}
	return &world, nil
}
