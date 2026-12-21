package game_core

type Stats struct {
	HP      int `yaml:"hp"`
	Attack  int `yaml:"attack"`
	Defense int `yaml:"defense"`
	Speed   int `yaml:"speed"`
}

type ItemStats struct {
	AttackBonus  int `yaml:"attack_bonus"`
	DefenseBonus int `yaml:"defense_bonus"`
}

type NPCStats struct{
	HP      int `yaml:"hp"`
}
