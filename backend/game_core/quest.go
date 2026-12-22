package game_core

type Quest struct {
	Name        string      `yaml:"name"`
	Description string      `yaml:"description"`
	Giver       string      `yaml:"giver"`
	Objectives  []Objective `yaml:"objectives"`
	Rewards     Reward      `yaml:"rewards"`
}

type Objective struct {
	Type     string `yaml:"type"`
	Target   string `yaml:"target"`
	Quantity int    `yaml:"quantity"`
}

type Reward struct {
	Items  []string `yaml:"items"`
	Events []string `yaml:"events"`
}
