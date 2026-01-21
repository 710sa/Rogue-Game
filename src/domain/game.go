package domain

type GameState struct {
	Player    *Player
	level     *Level
	isRunning bool
}
