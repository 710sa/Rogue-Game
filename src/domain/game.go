// src/domain/game.go
package domain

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

	switch g.level.canMoveTo(newX, newY) {
	case floorT:
		g.level.Cells[player.pos.Y][player.pos.X].Symbol = symFloor
		g.level.Cells[player.pos.Y][player.pos.X].iType = "floor"
		g.level.Cells[player.pos.Y][player.pos.X].enemy = nil
		g.level.Cells[player.pos.Y][player.pos.X].item = nil

		player.pos.X = newX
		player.pos.Y = newY

		g.level.Cells[newY][newX].Symbol = player.symbol
		g.level.Cells[newY][newX].iType = "player"
	case wallT:
		//TODO: wall
	case enemyT:
		attack(g.level, g.level.Cells[newY][newX].enemy, PLAYER)
	case itemT:
		takeItem(g.level, newX, newY)
		g.level.Cells[player.pos.Y][player.pos.X].Symbol = symFloor
		g.level.Cells[player.pos.Y][player.pos.X].iType = "floor"
		g.level.Cells[player.pos.Y][player.pos.X].enemy = nil
		g.level.Cells[player.pos.Y][player.pos.X].item = nil

		player.pos.X = newX
		player.pos.Y = newY

		g.level.Cells[newY][newX].Symbol = player.symbol
		g.level.Cells[newY][newX].iType = "player"
	case endT:
		g.gameState = EndLevel
	}
}

func (l *Level) canMoveTo(x, y int) int {
	switch l.Cells[y][x].iType {
	case "floor":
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

func takeItem(l *Level, x, y int) {
	switch item := l.Cells[y][x].item.(type) {
	case Potion:
		l.Player.Backpack.Potions = append(l.Player.Backpack.Potions, item)
	case Food:
		l.Player.Backpack.Food = append(l.Player.Backpack.Food, item)
	case *Weapon:
		l.Player.Backpack.Weapons = append(l.Player.Backpack.Weapons, *item)
	case Scroll:
		l.Player.Backpack.Scrolls = append(l.Player.Backpack.Scrolls, item)
	}
	l.Cells[y][x].item = nil
	l.Cells[y][x].enemy = nil
	l.Cells[y][x].iType = "floor"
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
