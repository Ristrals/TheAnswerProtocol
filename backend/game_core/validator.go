package game_core

import "fmt"

// ValidateWorld checks the integrity of the loaded world data.
// It returns an error when an invalid configuration or reference is found.
func ValidateWorld(world *WorldData) error {
	// Validate world configuration
	if world == nil {
		return fmt.Errorf("World doesn't exist")
	}

	// Validate location references
	_, ok := world.World.Locations[world.World.StartLocation]
	if !ok {
		return fmt.Errorf(
			"unknown start location: %s",
			world.World.StartLocation)
	}

	location, ok := world.World.Locations[world.World.RespawnLocation]
	if !ok {
		return fmt.Errorf(
			"unknown respawn location: %s",
			world.World.RespawnLocation)
	}

	if !location.Safe {
		return fmt.Errorf("players must respawn at a safe location")
	}

	for id, location := range world.World.Locations {
		for direction, target := range location.Exits {
			_, ok := world.World.Locations[target]
			if !ok {
				return fmt.Errorf(
					"location %s: exit %s points to unknown location %s",
					id, direction, target)
			}
		}
		for _, itemID := range location.Items {
			_, ok := world.Items[itemID]
			if !ok {
				return fmt.Errorf(
					"location %s: unknown item %s",
					id, itemID)
			}
		}
		for _, spawn := range location.Spawns {
			_, ok := world.Npcs[spawn.NpcType]
			if !ok {
				return fmt.Errorf(
					"location %s: unknown NPC %s",
					id, spawn.NpcType)
			}
			if spawn.Count <= 0 {
				return fmt.Errorf(
					"location %s: NPC %s has invalid spawn count: %d",
					id, spawn.NpcType, spawn.Count)
			}
		}
	}

	// Validate NPC drops
	for npcID, npc := range world.Npcs {
		for _, itemID := range npc.Drops {
			_, ok := world.Items[itemID]
			if !ok {
				return fmt.Errorf(
					"NPC %s: unknown drop item %s",
					npcID, itemID)
			}
		}
	}

	// Validate class references
	for classID, class := range world.Classes {
		for _, itemID := range class.StartingItems {
			_, ok := world.Items[itemID]
			if !ok {
				return fmt.Errorf(
					"class %s: unknown starting items %s",
					classID, itemID)
			}
		}
		_, ok := world.Items[class.SignatureWeapon]
		if !ok {
			return fmt.Errorf(
				"class %s: unknown signature weapon %s",
				classID, class.SignatureWeapon)
		}
	}

	// Validate item restrictions
	for itemID, item := range world.Items {
		for _, classID := range item.UsableBy {
			_, ok := world.Classes[classID]
			if !ok {
				return fmt.Errorf(
					"item %s: unknown class %s",
					itemID, classID)
			}
		}
	}

	// Validate quest references
	for questID, quest := range world.Quests {
		_, ok := world.Npcs[quest.Giver]
		if !ok {
			return fmt.Errorf(
				"quest %s: unknown giver %s",
				questID, quest.Giver)
		}
		for _, objective := range quest.Objectives {
			switch objective.Type {
			case "deliver":
				_, ok := world.Items[objective.Target]
				if !ok {
					return fmt.Errorf(
						"quest %s: unknown objective item %s",
						questID, objective.Target)
				}
			case "defeat":
				_, ok := world.Npcs[objective.Target]
				if !ok {
					return fmt.Errorf(
						"quest %s: unknown npc %s",
						questID, objective.Target)
				}
			default:
				return fmt.Errorf(
					"quest %s: unknown objective type %s",
					questID, objective.Type)
			}
			if objective.Quantity <= 0 {
				return fmt.Errorf(
					"objective %s has invalid quantity %d",
					objective.Target, objective.Quantity)
			}
		}
		for _, itemID := range quest.Rewards.Items {
			_, ok := world.Items[itemID]
			if !ok {
				return fmt.Errorf(
					"quest %s: unknown reward item %s",
					questID, itemID)
			}
		}
		for _, eventID := range quest.Rewards.Events {
			_, ok := world.Events[eventID]
			if !ok {
				return fmt.Errorf(
					"quest %s: unknown event %s",
					questID, eventID)
			}
		}
	}
	return nil
}
