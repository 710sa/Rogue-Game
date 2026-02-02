package datalayer

import (
	"encoding/json"
	"src/domain"
)

func (ps PositionSave) ToDomain() domain.Position {
	return domain.Position{X: ps.X, Y: ps.Y}
}

func (es EnemySave) ToDomain() *domain.Enemy {
	return &domain.Enemy{
		Pos:               es.Pos.ToDomain(),
		EnemyType:         es.EnemyType,
		Symbol:            []rune(es.Symbol)[0],
		Health:            es.Health,
		MaxHealth:         es.MaxHealth,
		Agility:           es.Agility,
		Strength:          es.Strength,
		Hostility:         es.Hostility,
		FirstHit:          es.FirstHit,
		AttackCoolDown:    es.AttackCoolDown,
		LastMove:          es.LastMove,
		IsVisible:         es.IsVisible,
		InvisibilityTimer: es.InvisibilityTimer,
	}
}

func (ws *WeaponSave) ToDomain() *domain.Weapon {
	if ws == nil {
		return nil
	}

	return &domain.Weapon{
		Item: domain.Item{
			Pos:      ws.Pos.ToDomain(),
			ItemType: ws.ItemType,
			SubType:  ws.SubType,
		},
		Symbol:     []rune(ws.Symbol)[0],
		Damage:     ws.Damage,
		Durability: ws.Durability,
	}
}

func (fs FoodSave) ToDomain() *domain.Food {
	return &domain.Food{
		Item: domain.Item{
			Pos:      fs.Pos.ToDomain(),
			ItemType: fs.ItemType,
			SubType:  fs.SubType,
		},
		Symbol:      []rune(fs.Symbol)[0],
		HealthBoost: fs.HealthBoost,
	}
}

func (ps PotionSave) ToDomain() *domain.Potion {
	return &domain.Potion{
		Item: domain.Item{
			Pos:      ps.Pos.ToDomain(),
			ItemType: ps.ItemType,
			SubType:  ps.SubType,
		},
		Symbol:   []rune(ps.Symbol)[0],
		Boost:    ps.Boost,
		Duration: ps.Duration,
	}
}

func (ss ScrollSave) ToDomain() *domain.Scroll {
	return &domain.Scroll{
		Item: domain.Item{
			Pos:      ss.Pos.ToDomain(),
			ItemType: ss.ItemType,
			SubType:  ss.SubType,
		},
		Symbol: []rune(ss.Symbol)[0],
		Boost:  ss.Boost,
	}
}

func (cs CellSave) ToDomain(enemies []*domain.Enemy) domain.Cell {
	cell := domain.Cell{
		IType:  cs.IType,
		Symbol: []rune(cs.Symbol)[0],
	}

	if cs.OriginalSymbol != "" {
		cell.OriginalSymbol = []rune(cs.OriginalSymbol)[0]
		cell.OriginalType = cs.OriginalType
	}

	if cs.EnemyIndex >= 0 && cs.EnemyIndex < len(enemies) {
		cell.Enemy = enemies[cs.EnemyIndex]
	}

	if cs.Item != nil {
		// определение типа
	}

	return cell
}

func (sg SaveGame) ToDomain() *domain.Game {
	game := &domain.Game{
		LevelNum:  sg.GameInfo.CurrentLevel,
		GameState: sg.GameInfo.GameState,
	}

	game.Player = sg.Player.ToDomain()

	game.Level = sg.Level.ToDomain()
	game.Level.Player = game.Player

	return game
}

func (ps PlayerSave) ToDomain() *domain.Player {
	return &domain.Player{
		Pos:             ps.Pos.ToDomain(),
		Symbol:          []rune(ps.Symbol)[0],
		MaxHealth:       ps.MaxHealth,
		CurrentHealth:   ps.CurrentHealth,
		Strength:        ps.Strength,
		Agility:         ps.Agility,
		Backpack:        ps.Backpack.ToDomain(),
		CurrentWeapon:   ps.CurrentWeapon.ToDomain(),
		SheathWeapon:    ps.SheathWeapon.ToDomain(),
		Gold:            ps.Gold,
		Sleep:           ps.Sleep,
		HealthBoosted:   ps.HealthBoosted,
		AgilityBoosted:  ps.AgilityBoosted,
		StrengthBoosted: ps.StrengthBoosted,
	}
}

func (is InventorySave) ToDomain() *domain.Inventory {
	inventory := &domain.Inventory{
		Weapons: make([]domain.Weapon, len(is.Weapons)),
		Food:    make([]domain.Food, len(is.Food)),
		Potions: make([]domain.Potion, len(is.Potions)),
		Scrolls: make([]domain.Scroll, len(is.Scrolls)),
	}

	for i, weapon := range is.Weapons {
		weaponDomain := weapon.ToDomain()
		if weaponDomain != nil {
			inventory.Weapons[i] = *weaponDomain
		}
	}

	for i, food := range is.Food {
		foodDomain := food.ToDomain()
		if foodDomain != nil {
			inventory.Food[i] = *foodDomain
		}
	}

	for i, potion := range is.Potions {
		potionDomain := potion.ToDomain()
		if potionDomain != nil {
			inventory.Potions[i] = *potionDomain
		}
	}

	for i, scroll := range is.Scrolls {
		scrollDomain := scroll.ToDomain()
		if scrollDomain != nil {
			inventory.Scrolls[i] = *scrollDomain
		}
	}

	return inventory
}

func (ls LevelSave) ToDomain() *domain.Level {
	level := &domain.Level{
		Width:     ls.Width,
		Height:    ls.Height,
		Num:       ls.Num,
		Rooms:     [3][3]*domain.Room{},
		RoomsList: make([]*domain.Room, len(ls.RoomsList)),
		Enemies:   make([]*domain.Enemy, len(ls.Enemies)),
		Cells:     make([][]domain.Cell, ls.Height),
		Corridors: make([]domain.Corridor, len(ls.Corridors)),
		Messages:  ls.Messages,
		Items:     make([]interface{}, 0),
	}

	for i, enemy := range ls.Enemies {
		level.Enemies[i] = enemy.ToDomain()
	}

	for i, room := range ls.RoomsList {
		level.RoomsList[i] = room.ToDomain()
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			level.Rooms[y][x] = ls.Rooms[y][x].ToDomain()
		}
	}

	for y := 0; y < ls.Height; y++ {
		level.Cells[y] = make([]domain.Cell, ls.Width)
		for x := 0; x < ls.Width; x++ {
			level.Cells[y][x] = ls.Cells[y][x].ToDomain(level.Enemies)
		}
	}

	for i, corridor := range ls.Corridors {
		level.Corridors[i] = corridor.ToDomain()
	}

	for _, item := range ls.Items {
		if itemMap, ok := item.(map[string]interface{}); ok {
			if itemType, ok := itemMap["item_type"].(string); ok {
				switch itemType {
				case "weapon":
					// мапа в weapon
				}
			}
		}
	}
	for _, itemData := range ls.Items {
		// Преобразуем в JSON для разбора
		jsonBytes, _ := json.Marshal(itemData)

		// Пробуем определить тип по структуре
		var tempMap map[string]interface{}
		json.Unmarshal(jsonBytes, &tempMap)

		// Определяем тип предмета по наличию специфичных полей
		if damage, hasDamage := tempMap["damage"]; hasDamage && damage != nil {
			// Это оружие
			var weaponSave WeaponSave
			json.Unmarshal(jsonBytes, &weaponSave)
			if weaponDom := weaponSave.ToDomain(); weaponDom != nil {
				level.Items = append(level.Items, weaponDom)
			}
		} else if healthBoost, hasHealthBoost := tempMap["health_boost"]; hasHealthBoost && healthBoost != nil {
			// Это еда
			var foodSave FoodSave
			json.Unmarshal(jsonBytes, &foodSave)
			if foodDom := foodSave.ToDomain(); foodDom != nil {
				level.Items = append(level.Items, foodDom)
			}
		} else if duration, hasDuration := tempMap["duration"]; hasDuration && duration != nil {
			// Это зелье
			var potionSave PotionSave
			json.Unmarshal(jsonBytes, &potionSave)
			if potionDom := potionSave.ToDomain(); potionDom != nil {
				level.Items = append(level.Items, potionDom)
			}
		} else if boost, hasBoost := tempMap["boost"]; hasBoost && boost != nil {
			// Это свиток
			var scrollSave ScrollSave
			json.Unmarshal(jsonBytes, &scrollSave)
			if scrollDom := scrollSave.ToDomain(); scrollDom != nil {
				level.Items = append(level.Items, scrollDom)
			}
		}
	}

	return level
}

func (rs RoomSave) ToDomain() *domain.Room {
	room := &domain.Room{
		X:         rs.X,
		Y:         rs.Y,
		Width:     rs.Width,
		Height:    rs.Height,
		SectorNum: rs.SectorNum,
		SectorX:   rs.SectorX,
		SectorY:   rs.SectorY,
		StartRoom: rs.StartRoom,
		Connect:   rs.Connect,
	}

	for i := 0; i < 4; i++ {
		room.Doors[i] = rs.Doors[i].ToDomain()
	}

	return room
}

func (cs CorridorSave) ToDomain() domain.Corridor {
	points := make([]domain.Position, len(cs.Points))
	for i, point := range cs.Points {
		points[i] = point.ToDomain()
	}

	return domain.Corridor{
		Points: points,
		Type:   cs.Type,
	}
}
