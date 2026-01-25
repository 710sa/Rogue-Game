// src/domain/game.go
package domain

const (
	MenuState     = 0
	PlayingState  = 1
	GameOverState = 2
)

type Game struct {
	level     *Level
	gameState int
}

func NewGame() *Game {
	game := &Game{
		gameState: PlayingState,
	}
	game.level = InitLevel(1)
	game.level.GenerateLevel()
	return game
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

	//можно удалить я думаю
	if newX < 0 || newY < 0 || newY >= len(g.level.Map) || newX >= len(g.level.Map[0]) {
		return
	}

	if g.level.canMoveTo(newX, newY) {
		g.level.Map[player.pos.Y][player.pos.X] = '.'

		player.pos.X = newX
		player.pos.Y = newY

		g.level.Map[newY][newX] = player.symbol

	}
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
