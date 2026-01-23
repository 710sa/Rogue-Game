package domain

type GameState struct {
	player    *Player
	level     *Level
	isRunning bool
}

func newGame(x, y int) *GameState {
	level := CreateLevel(1)
	player := CreatePlayer(level.rooms[0].width/2, level.rooms[0].height/2)
	return &GameState{
		level:     level,
		player:    player,
		isRunning: true,
	}
}
