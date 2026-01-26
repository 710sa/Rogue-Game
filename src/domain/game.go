// src/domain/game.go
package domain

const (
	MenuState     = 0
	PlayingState  = 1
	GameOverState = 2
	EndLevel      = 3
	EndGame       = 4
	PLAYER        = "PLAYER"
	ENEMY         = "ENEMY"
)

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
	if g.levelNum <= 2 {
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

	newX := player.pos.X + x
	newY := player.pos.Y + y

	switch g.level.canMoveTo(newX, newY) {
	case 0:
		g.level.Cells[player.pos.Y][player.pos.X].Symbol = '🟢'

		player.pos.X = newX
		player.pos.Y = newY

		g.level.Cells[newY][newX].Symbol = player.symbol
	case 1:
		//TODO: wall
	case 2:
		attack(g.level, g.level.Cells[newY][newX].enemy, PLAYER)
	case 3:
		takeItem(g.level, x, y)
	case 4:
		g.gameState = EndLevel
	default:
	}
}

func takeItem(l *Level, x, y int) {
	switch item := l.Cells[y][x].item.(type) {
	case Potion:
		l.Player.Backpack.Potions = append(l.Player.Backpack.Potions, item)
	case Food:
		l.Player.Backpack.Food = append(l.Player.Backpack.Food, item)
	case Weapon:
		l.Player.Backpack.Weapons = append(l.Player.Backpack.Weapons, item)
	case Scroll:
		l.Player.Backpack.Scrolls = append(l.Player.Backpack.Scrolls, item)
	}
	l.Cells[y][x].item = nil
	l.Cells[y][x].enemy = nil
	l.Cells[y][x].item = "floor"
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
