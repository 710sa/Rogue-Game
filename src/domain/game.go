// src/domain/game.go
package domain

import "fmt"

type Game struct {
	level     *Level
	player    *Player
	levelNum  int
	gameState int
}

func NewGame() *Game {
	game := &Game{
		gameState: PlayingState,
		levelNum:  1,
	}
	game.player = CreatePlayer(0, 0)
	game.level = InitLevel(game.levelNum)
	game.level.Player = game.player
	game.level.GenerateLevel()
	for i := range 9 {
		game.player.Backpack.Weapons = append(game.player.Backpack.Weapons, *createWeapon(1, itemWeapon, weaponSword, Position{i, i}))
	}
	return game
}

func (g *Game) NewLevel() {
	g.levelNum += 1
	if g.levelNum <= 21 {
		g.level = InitLevel(g.levelNum)
		g.level.Player = g.player
		g.level.GenerateLevel()
		g.gameState = PlayingState
	} else {
		g.gameState = EndGame
	}
}

func (g *Game) MovePlayer(x, y int) {
	if g.gameState != PlayingState {
		return
	}

	player := g.level.Player
	if player == nil {
		return
	}

	if player.Sleep {
		player.Sleep = false
		return
	}

	newX := player.pos.X + x
	newY := player.pos.Y + y

	var originalSymbol rune
	var originalType string
	currentCell := &g.level.Cells[player.pos.Y][player.pos.X]
	if currentCell.iType == "player_on_item" {
		originalSymbol = currentCell.originalSymbol
		originalType = currentCell.originalType
	}

	switch g.level.canMoveTo(newX, newY) {
	case floorT:
		if currentCell.iType == "player_on_item" {
			if currentCell.originalType == "weapon" && g.level.Player.CurrentWeapon != nil {
				weaponFromCell := currentCell.item.(*Weapon)
				weaponFromPlayer := g.level.Player.CurrentWeapon
				g.level.Player.CurrentWeapon = weaponFromCell
				currentCell.Symbol = weaponFromPlayer.symbol
				currentCell.iType = weaponFromPlayer.itemType
				currentCell.item = weaponFromPlayer
			} else if currentCell.originalType == "weapon" && g.level.Player.SheathWeapon != nil {
				weaponFromCell := currentCell.item.(*Weapon)
				weaponFromPlayer := g.level.Player.SheathWeapon
				g.level.Player.SheathWeapon = weaponFromCell
				currentCell.Symbol = weaponFromPlayer.symbol
				currentCell.iType = weaponFromPlayer.itemType
				currentCell.item = weaponFromPlayer
			} else {
				currentCell.Symbol = originalSymbol
				currentCell.iType = originalType
			}
		} else {
			currentCell.Symbol = symFloor
			currentCell.iType = "floor"
		}

		player.pos.X = newX
		player.pos.Y = newY
		g.level.Cells[newY][newX].Symbol = player.symbol
		g.level.Cells[newY][newX].iType = "player"

	case wallT:
		// TODO:

	case enemyT:
		attack(g.level, g.level.Cells[newY][newX].enemy, PLAYER)

	case itemT:
		if currentCell.iType == "player_on_item" {
			currentCell.Symbol = originalSymbol
			currentCell.iType = originalType
		} else {
			currentCell.Symbol = symFloor
			currentCell.iType = "floor"
		}

		itemTaken := takeItem(g.level, newX, newY)

		if itemTaken {
			player.pos.X = newX
			player.pos.Y = newY
			g.level.Cells[newY][newX].Symbol = player.symbol
			g.level.Cells[newY][newX].iType = "player"
		} else {
			newCell := &g.level.Cells[newY][newX]
			newCell.originalSymbol = newCell.Symbol
			newCell.originalType = newCell.iType

			player.pos.X = newX
			player.pos.Y = newY
			newCell.Symbol = player.symbol
			newCell.iType = "player_on_item"
		}

	case endT:
		g.gameState = EndLevel
	}
}

func (l *Level) canMoveTo(x, y int) int {
	switch l.Cells[y][x].iType {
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
	for _, en := range g.level.Enemies {
		move := false

		if attackRange(g.level.Player, en) {
			attack(g.level, en, ENEMY)
			move = true
		} else if agressiveRange(g.level.Player, en) {
			move = moveToPlayer(g.level, en)
		}

		if !move {
			usualEnemyMove(g.level, en)
		}

		if en.enemyType == Ghost {
			if attackRange(g.level.Player, en) {
				if !(en.isVisible) {
					en.isVisible = true
					onOrOffInvise(g.level, en)
				}
				en.invisibilityTimer = 3
			} else {
				en.invisibilityTimer -= 1
				if en.invisibilityTimer == 0 {
					en.invisibilityTimer = 3
					en.isVisible = !(en.isVisible)
					onOrOffInvise(g.level, en)
				}
			}

		}
	}
}

func onOrOffInvise(l *Level, en *Enemy) {
	if en.isVisible {
		en.symbol = symGhost
		l.Cells[en.pos.Y][en.pos.X].Symbol = en.symbol
	} else {
		en.symbol = symWall //symFloor
		l.Cells[en.pos.Y][en.pos.X].Symbol = symWall
	}
}

func takeItem(l *Level, x, y int) bool {
	itTaked := false
	switch item := l.Cells[y][x].item.(type) {
	case Potion:
		if len(l.Player.Backpack.Potions) < 9 {
			l.Player.Backpack.Potions = append(l.Player.Backpack.Potions, item)

			mes := fmt.Sprintf("Вы подобрали %c.", item.symbol)
			AddMessage(l, mes)

			l.Cells[y][x].item = nil
			l.Cells[y][x].iType = "floor"
			itTaked = true
		}
	case Food:
		if len(l.Player.Backpack.Food) < 9 {
			l.Player.Backpack.Food = append(l.Player.Backpack.Food, item)

			mes := fmt.Sprintf("Вы подобрали %c.", item.symbol)
			AddMessage(l, mes)

			l.Cells[y][x].item = nil
			l.Cells[y][x].iType = "floor"
			itTaked = true
		}
	case *Weapon:
		if l.Player.CurrentWeapon == nil && l.Player.SheathWeapon == nil {

			mes := fmt.Sprintf("Вы подобрали %c.", item.symbol)
			AddMessage(l, mes)

			l.Player.SheathWeapon = item
			l.Cells[y][x].item = nil
			l.Cells[y][x].iType = "floor"
			itTaked = true
		} else if len(l.Player.Backpack.Weapons) < 9 {
			l.Player.Backpack.Weapons = append(l.Player.Backpack.Weapons, *item)

			mes := fmt.Sprintf("Вы подобрали %c.", item.symbol)
			AddMessage(l, mes)

			l.Cells[y][x].item = nil
			l.Cells[y][x].iType = "floor"
			itTaked = true
		}
	case Scroll:
		if len(l.Player.Backpack.Scrolls) < 9 {
			l.Player.Backpack.Scrolls = append(l.Player.Backpack.Scrolls, item)

			mes := fmt.Sprintf("Вы подобрали %c.", item.symbol)
			AddMessage(l, mes)

			l.Cells[y][x].item = nil
			l.Cells[y][x].iType = "floor"
			itTaked = true
		}
	}
	return itTaked
}

func (g *Game) GoToMenu() {
	g.gameState = MenuState
}

func (g *Game) GetStatus() int {
	return g.gameState
}

func (g *Game) GetCurrentLevel() Level {
	return *g.level
}

func (g *Game) GetPlayer() *Player {
	return g.level.Player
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
