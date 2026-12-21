package game_core

type	NPC struct{
	Name	string	`yaml:"name"`
	Description	string	`yaml:"description"`
	Dialogue	[]string	`yaml:"dialogue"`
	Stats	NPCStats	`yaml:"stats"`
}
