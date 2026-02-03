package datalayer

import "src/domain"

func ConvertPosition(pos domain.Position) PositionSave {
	return PositionSave{X: pos.X, Y: pos.Y}
}

func ConvertEnemy(enemy *domain.Enemy) EnemySave {
	if enemy == nil {
		return EnemySave{}
	}

	return EnemySave{
		Pos:               ConvertPosition(enemy.Pos),
		EnemyType:         enemy.EnemyType,
		Symbol:            string(enemy.Symbol),
		Health:            enemy.Health,
		MaxHealth:         enemy.MaxHealth,
		Agility:           enemy.Agility,
		Strength:          enemy.Strength,
		Hostility:         enemy.Hostility,
		FirstHit:          enemy.FirstHit,
		AttackCoolDown:    enemy.AttackCoolDown,
		LastMove:          enemy.LastMove,
		IsVisible:         enemy.IsVisible,
		InvisibilityTimer: enemy.InvisibilityTimer,
		Hiding:            enemy.Hiding,
	}
}

func ConvertWeapon(weapon *domain.Weapon) *WeaponSave {
	if weapon == nil {
		return nil
	}

	return &WeaponSave{
		ItemSave: ItemSave{
			Pos:      ConvertPosition(weapon.Pos),
			ItemType: weapon.ItemType,
			SubType:  weapon.SubType,
			Symbol:   string(weapon.Symbol),
		},
		Damage:     weapon.Damage,
		Durability: weapon.Durability,
	}
}

func ConvertFood(food *domain.Food) *FoodSave {
	return &FoodSave{
		ItemSave: ItemSave{
			Pos:      ConvertPosition(food.Pos),
			ItemType: food.ItemType,
			SubType:  food.SubType,
			Symbol:   string(food.Symbol),
		},
		HealthBoost: food.HealthBoost,
	}
}

func ConvertPotion(potion *domain.Potion) *PotionSave {
	return &PotionSave{
		ItemSave: ItemSave{
			Pos:      ConvertPosition(potion.Pos),
			ItemType: potion.ItemType,
			SubType:  potion.SubType,
			Symbol:   string(potion.Symbol),
		},
		Boost:    potion.Boost,
		Duration: potion.Duration,
	}
}

func ConvertScroll(scroll *domain.Scroll) *ScrollSave {
	return &ScrollSave{
		ItemSave: ItemSave{
			Pos:      ConvertPosition(scroll.Pos),
			ItemType: scroll.ItemType,
			SubType:  scroll.SubType,
			Symbol:   string(scroll.Symbol),
		},
		Boost: scroll.Boost,
	}
}

func ConvertCell(cell domain.Cell, enemyIndexMap map[*domain.Enemy]int) CellSave {
	cellSave := CellSave{
		IType:  cell.IType,
		Symbol: string(cell.Symbol),
	}

	if cell.OriginalSymbol != 0 {
		cellSave.OriginalSymbol = string(cell.OriginalSymbol)
		cellSave.OriginalType = cell.OriginalType
	}

	cellSave.EnemyIndex = -1
	if cell.Enemy != nil {
		if index, exists := enemyIndexMap[cell.Enemy]; exists {
			cellSave.EnemyIndex = index
		}
	}

	if cell.Item != nil {
		if cell.Item != nil {
			switch item := cell.Item.(type) {
			case *domain.Weapon:
				cellSave.Item = ConvertWeapon(item)
			case *domain.Food:
				cellSave.Item = ConvertFood(item)
			case *domain.Potion:
				cellSave.Item = ConvertPotion(item)
			case *domain.Scroll:
				cellSave.Item = ConvertScroll(item)
			}
		}

	}

	return cellSave
}

func ConvertRoom(room *domain.Room) RoomSave {
	if room == nil {
		return RoomSave{}
	}

	roomSave := RoomSave{
		X:         room.X,
		Y:         room.Y,
		Width:     room.Width,
		Height:    room.Height,
		SectorNum: room.SectorNum,
		SectorX:   room.SectorX,
		SectorY:   room.SectorY,
		StartRoom: room.StartRoom,
		Connect:   room.Connect,
		Visited:   room.Visited,
	}

	for i := 0; i < 4; i++ {
		roomSave.Doors[i] = ConvertPosition(room.Doors[i])
	}

	return roomSave
}

func ConvertCorridor(corridor domain.Corridor) CorridorSave {
	points := make([]PositionSave, len(corridor.Points))
	for i, point := range corridor.Points {
		points[i] = ConvertPosition(point)
	}

	return CorridorSave{
		Points: points,
		Type:   corridor.Type,
	}
}

func ConvertLevel(level *domain.Level) LevelSave {
	if level == nil {
		return LevelSave{}
	}

	enemyIndexMap := make(map[*domain.Enemy]int)
	for i, enemy := range level.Enemies {
		enemyIndexMap[enemy] = i
	}

	enemies := make([]EnemySave, len(level.Enemies))
	for i, enemy := range level.Enemies {
		enemies[i] = ConvertEnemy(enemy)
	}

	cells := make([][]CellSave, level.Height)
	for y := 0; y < level.Height; y++ {
		cells[y] = make([]CellSave, level.Width)
		for x := 0; x < level.Width; x++ {
			cells[y][x] = ConvertCell(level.Cells[y][x], enemyIndexMap)
		}
	}

	rooms := [3][3]RoomSave{}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if level.Rooms[y][x] != nil {
				rooms[y][x] = ConvertRoom(level.Rooms[y][x])
			}
		}
	}

	roomsList := make([]RoomSave, len(level.RoomsList))
	for i, room := range level.RoomsList {
		roomsList[i] = ConvertRoom(room)
	}

	corridors := make([]CorridorSave, len(level.Corridors))
	for i, corridor := range level.Corridors {
		corridors[i] = ConvertCorridor(corridor)
	}

	var items []interface{}
	for _, item := range level.Items {
		switch item := item.(type) {
		case *domain.Weapon:
			items = append(items, ConvertWeapon(item))
		case *domain.Food:
			items = append(items, ConvertFood(item))
		case *domain.Potion:
			items = append(items, ConvertPotion(item))
		case *domain.Scroll:
			items = append(items, ConvertScroll(item))
		}
	}

	return LevelSave{
		Width:     level.Width,
		Height:    level.Height,
		Num:       level.Num,
		Rooms:     rooms,
		RoomsList: roomsList,
		Enemies:   enemies,
		Cells:     cells,
		Items:     items,
		Corridors: corridors,
		Messages:  level.Messages,
	}
}

func ConvertPlayer(player *domain.Player) PlayerSave {
	if player == nil {
		return PlayerSave{}
	}

	return PlayerSave{
		Pos:             ConvertPosition(player.Pos),
		Symbol:          string(player.Symbol),
		MaxHealth:       player.MaxHealth,
		CurrentHealth:   player.CurrentHealth,
		Strength:        player.Strength,
		Agility:         player.Agility,
		Backpack:        ConvertInventory(player.Backpack),
		CurrentWeapon:   ConvertWeapon(player.CurrentWeapon),
		SheathWeapon:    ConvertWeapon(player.SheathWeapon),
		Gold:            player.Gold,
		Sleep:           player.Sleep,
		HealthBoosted:   player.HealthBoosted,
		AgilityBoosted:  player.AgilityBoosted,
		StrengthBoosted: player.StrengthBoosted,
		Stats:           ConvertStats(player.Stats),
	}
}

func ConvertInventory(inventory *domain.Inventory) InventorySave {
	if inventory == nil {
		return InventorySave{}
	}

	invSave := InventorySave{
		Weapons: make([]WeaponSave, len(inventory.Weapons)),
		Food:    make([]FoodSave, len(inventory.Food)),
		Potions: make([]PotionSave, len(inventory.Potions)),
		Scrolls: make([]ScrollSave, len(inventory.Scrolls)),
	}

	for i, weapon := range inventory.Weapons {
		invSave.Weapons[i] = *ConvertWeapon(&weapon)
	}

	for i, food := range inventory.Food {
		invSave.Food[i] = *ConvertFood(&food)
	}

	for i, potion := range inventory.Potions {
		invSave.Potions[i] = *ConvertPotion(&potion)
	}

	for i, scroll := range inventory.Scrolls {
		invSave.Scrolls[i] = *ConvertScroll(&scroll)
	}

	return invSave
}

func ConvertStats(stats *domain.GameStats) StatsSave {
	if stats == nil {
		return StatsSave{}
	}
	return StatsSave{
		Gold:            stats.Gold,
		MaxLevel:        stats.MaxLevel,
		Frags:           stats.Frags,
		FoodUseCount:    stats.FoodUseCount,
		ScrollUseCount:  stats.ScrollUseCount,
		PotionsUseCount: stats.PotionsUseCount,
		PlayerHitsCount: stats.PlayerHitsCount,
		EnemyHitsCount:  stats.EnemyHitsCount,
		StepsCount:      stats.StepsCount,
	}
}
