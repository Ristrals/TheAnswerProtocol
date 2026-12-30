package game_core

type Player struct {
	ID             string
	Name           string
	ClassID        string
	Location       string
	Stats          Stats
	MaxHP          int
	Inventory      []string
	EquippedWeapon string
	EquippedArmor  string
}
