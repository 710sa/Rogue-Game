// src/domain/game.go
package domain

import "fmt"

type Game struct {
	Level     *Level  `json:"level"`
	Player    *Player `json:"player"`
	LevelNum  int     `json:"level_num"`
	GameState int     `json:"game_state"`
}

type GameStats struct {
	Gold 			float32
	MaxLevel        int
	Frags           int
	FoodUseCount    int
	ScrollUseCount  int
	PotionsUseCount int
	PlayerHitsCount int
	EnemyHitsCount  int
	CellsCount 	    int
}

func NewGame() *Game {
	game := &Game{
		GameState: MenuState,
		LevelNum:  1,
	}
	game.Player = CreatePlayer(0, 0)
	game.Level = InitLevel(game.LevelNum)
	game.Level.Player = game.Player
	game.Level.GenerateLevel()
	// for i := range 9 {
	// 	game.Player.Backpack.Potions = append(game.Player.Backpack.Potions, *createPotion(1, itemPotion, PotionHealth, Position{i, i}))
	// }
	return game
}

func (g *Game) NewLevel() {
	g.LevelNum += 1
	if g.LevelNum <= 21 {
		g.Level = InitLevel(g.LevelNum)
		g.Level.Player = g.Player
		g.Level.GenerateLevel()
		g.GameState = PlayingState
	} else {
		g.GameState = EndGame
	}
}

func (g *Game) MovePlayer(x, y int) {
	if g.GameState != PlayingState {
		return
	}

	player := g.Level.Player
	if player == nil {
		return
	}

	if player.Sleep {
		player.Sleep = false
		return
	}

	newX := player.Pos.X + x
	newY := player.Pos.Y + y

	var originalSymbol rune
	var originalType string
	currentCell := &g.Level.Cells[player.Pos.Y][player.Pos.X]
	if currentCell.IType == "player_on_item" {
		originalSymbol = currentCell.OriginalSymbol
		originalType = currentCell.OriginalType
	}

	switch g.Level.canMoveTo(newX, newY) {
	case floorT:
		if currentCell.IType == "player_on_item" {
			if currentCell.OriginalType == "weapon" && g.Level.Player.CurrentWeapon != nil {
				switchWeapon(currentCell, &g.Level.Player.CurrentWeapon)
			} else if currentCell.OriginalType == "weapon" && g.Level.Player.SheathWeapon != nil {
				switchWeapon(currentCell, &g.Level.Player.SheathWeapon)
			} else {
				currentCell.Symbol = originalSymbol
				currentCell.IType = originalType
			}
		} else {
			currentCell.Symbol = symFloor
			currentCell.IType = "floor"
		}

		player.Pos.X = newX
		player.Pos.Y = newY
		g.Level.Cells[newY][newX].Symbol = player.Symbol
		g.Level.Cells[newY][newX].IType = "player"

	case wallT:
		// TODO:

	case enemyT:
		attack(g.Level, g.Level.Cells[newY][newX].Enemy, PLAYER)

	case itemT:
		if currentCell.IType == "player_on_item" {
			currentCell.Symbol = originalSymbol
			currentCell.IType = originalType
		} else {
			currentCell.Symbol = symFloor
			currentCell.IType = "floor"
		}

		itemTaken := takeItem(g.Level, newX, newY)

		if itemTaken {
			player.Pos.X = newX
			player.Pos.Y = newY
			g.Level.Cells[newY][newX].Symbol = player.Symbol
			g.Level.Cells[newY][newX].IType = "player"
		} else {
			newCell := &g.Level.Cells[newY][newX]
			newCell.OriginalSymbol = newCell.Symbol
			newCell.OriginalType = newCell.IType

			player.Pos.X = newX
			player.Pos.Y = newY
			newCell.Symbol = player.Symbol
			newCell.IType = "player_on_item"
		}

	case endT:
		g.GameState = EndLevel
	}

	updateVisitedRooms(g.Level)
}

func switchWeapon(floor *Cell, playerWeapon **Weapon) {
	weaponFromCell := floor.Item.(*Weapon)
	weaponFromPlayer := *playerWeapon
	*playerWeapon = weaponFromCell
	floor.Symbol = weaponFromPlayer.Symbol
	floor.IType = weaponFromPlayer.ItemType
	floor.Item = weaponFromPlayer
}

func (l *Level) canMoveTo(x, y int) int {
	switch l.Cells[y][x].IType {
	case "floor", "player_on_item":
		return floorT
	case "wall", "empty":
		return wallT
	case "enemy":
		return enemyT
	case "item", "food", "weapon", "scroll", "potion":
		return itemT
	case "end":
		return endT
	default:
		return 0
	}
}

func (g *Game) MoveEnemy() {
	for _, en := range g.Level.Enemies {
		if en.EnemyType == Mimic {
			if en.Hiding && !attackRange(g.Level.Player, en) {
				continue
			} else if en.Hiding && attackRange(g.Level.Player, en) {
				en.Hiding = false
				en.Symbol = symMimic
				g.Level.Cells[en.Pos.Y][en.Pos.X].Symbol = en.Symbol
			}
		}

		move := false

		if attackRange(g.Level.Player, en) {
			attack(g.Level, en, ENEMY)
			move = true
		} else if agressiveRange(g.Level.Player, en) {
			move = moveToPlayer(g.Level, en)
		}

		if !move {
			usualEnemyMove(g.Level, en)
		}

		if en.EnemyType == Ghost {
			if attackRange(g.Level.Player, en) {
				if !(en.IsVisible) {
					en.IsVisible = true
					onOrOffInvise(g.Level, en)
				}
				en.InvisibilityTimer = 3
			} else {
				en.InvisibilityTimer -= 1
				if en.InvisibilityTimer == 0 {
					en.InvisibilityTimer = 3
					en.IsVisible = !(en.IsVisible)
					onOrOffInvise(g.Level, en)
				}
			}

		}
	}
}

func onOrOffInvise(l *Level, en *Enemy) {
	if en.IsVisible {
		en.Symbol = symGhost
		l.Cells[en.Pos.Y][en.Pos.X].Symbol = en.Symbol
	} else {
		en.Symbol = symFloor
		l.Cells[en.Pos.Y][en.Pos.X].Symbol = symFloor
	}
}

func removeItemFromSlice(l *Level, itemToRemove any) {
    for i, item := range l.Items {
        if item == itemToRemove {
            l.Items = append(l.Items[:i], l.Items[i+1:]...)
            return
        }
    }
}

func takeItem(l *Level, x, y int) bool {
    cell := &l.Cells[y][x]
    if cell.Item == nil {
        return false
    }
    
    itTaked := false
    switch item := cell.Item.(type) {
    case *Potion:
        if len(l.Player.Backpack.Potions) < 9 {
            potionCopy := *item
            l.Player.Backpack.Potions = append(l.Player.Backpack.Potions, potionCopy)
            mes := fmt.Sprintf("Вы подобрали %c.", item.Symbol)
            AddMessage(l, mes)
            cell.Item = nil
            cell.Symbol = symFloor
            cell.IType = "floor"
            l.RenderMap[y][x] = symFloor
            removeItemFromSlice(l, item)
            itTaked = true
        }
    case *Food:
        if len(l.Player.Backpack.Food) < 9 {
            foodCopy := *item
            l.Player.Backpack.Food = append(l.Player.Backpack.Food, foodCopy)
            mes := fmt.Sprintf("Вы подобрали %c.", item.Symbol)
            AddMessage(l, mes)
            cell.Item = nil
            cell.Symbol = symFloor
            cell.IType = "floor"
            l.RenderMap[y][x] = symFloor
            removeItemFromSlice(l, item)
            itTaked = true
        }
    case *Weapon:
        if l.Player.CurrentWeapon == nil && l.Player.SheathWeapon == nil {
            mes := fmt.Sprintf("Вы подобрали %c.", item.Symbol)
            AddMessage(l, mes)
            l.Player.SheathWeapon = item
            cell.Item = nil
            cell.Symbol = symFloor
            cell.IType = "floor"
            l.RenderMap[y][x] = symFloor
            removeItemFromSlice(l, item)
            itTaked = true
        } else if len(l.Player.Backpack.Weapons) < 9 {
            weaponCopy := *item
            l.Player.Backpack.Weapons = append(l.Player.Backpack.Weapons, weaponCopy)
            mes := fmt.Sprintf("Вы подобрали %c.", item.Symbol)
            AddMessage(l, mes)
            cell.Item = nil
            cell.Symbol = symFloor
            cell.IType = "floor"
            l.RenderMap[y][x] = symFloor
            removeItemFromSlice(l, item)
            itTaked = true
        }
    case *Scroll:
        if len(l.Player.Backpack.Scrolls) < 9 {
            scrollCopy := *item
            l.Player.Backpack.Scrolls = append(l.Player.Backpack.Scrolls, scrollCopy)
            mes := fmt.Sprintf("Вы подобрали %c.", item.Symbol)
            AddMessage(l, mes)
            cell.Item = nil
            cell.Symbol = symFloor
            cell.IType = "floor"
            l.RenderMap[y][x] = symFloor
            removeItemFromSlice(l, item)
            itTaked = true
        }
    }
    return itTaked
}

func (g *Game) GoToMenu() {
	g.GameState = MenuState
}

func (g *Game) GetStatus() int {
	return g.GameState
}

func (g *Game) GoToPausedMenu() {
	g.GameState = PausedState
}

func (g *Game) GetCurrentLevel() Level {
	return *g.Level
}

func (g *Game) GetPlayer() *Player {
	return g.Level.Player
}

func (g *Game) ContinueGame() {
	g.GameState = PlayingState
}

func AddMessage(l *Level, message string) {
	if l.Messages == nil {
		l.Messages = make([]string, 0)
	}

	if len(l.Messages) >= 11 {
		l.Messages = l.Messages[1:]
	}

	l.Messages = append(l.Messages, message)
}

func (g *Game) OnOffCheats() {
	g.Level.Cheats = !(g.Level.Cheats)
}


