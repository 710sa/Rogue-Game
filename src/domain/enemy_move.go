package domain

import (
	"math/rand"
)

func abs(number int) int {
	if number < 0 {
		number *= -1
	}
	return number
}

func attackRange(player *Player, enemy *Enemy) bool {
	dx := abs(player.pos.X - enemy.pos.X)
	dy := abs(player.pos.Y - enemy.pos.Y)
	return (dx == 1 && dy == 0) || (dx == 0 && dy == 1) || (enemy.enemyType == SnakeMage && dx == 1 && dy == 1)
}

func agressiveRange(player *Player, enemy *Enemy) bool {
	var dist int = 0
	dist += abs(player.pos.X - enemy.pos.X)
	dist += abs(player.pos.Y - enemy.pos.Y)
	return dist <= enemy.hostility
}

func moveToPlayer() {
	return
}

func usualEnemyMove(level *Level, enemy *Enemy) {
	switch enemy.enemyType {
	case Zombie:
		moveZoAndVam(level, enemy, 4)
	case Vampire:
		moveZoAndVam(level, enemy, 8)
	case Ghost:
		moveGhost(level, enemy)
	case Ogre:
		moveOgre(level, enemy, 4)
	case SnakeMage:
		moveSnake(level, enemy)
	}
}

func moveZoAndVam(l *Level, enemy *Enemy, count int) {
	maxAttempts := 100
	move := false
	for attempt := 0; attempt < maxAttempts && !move; attempt++ {
		dir := rand.Intn(count)

		newX := enemy.pos.X + directionData[dir].dx
		newY := enemy.pos.Y + directionData[dir].dy

		if l.Cells[newY][newX].iType != "floor" {
			continue
		}

		l.Cells[enemy.pos.Y][enemy.pos.X].enemy = nil
		l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = symFloor
		l.Cells[enemy.pos.Y][enemy.pos.X].iType = "floor"

		enemy.pos.X = newX
		enemy.pos.Y = newY

		l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
		l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = enemy.symbol
		l.Cells[enemy.pos.Y][enemy.pos.X].iType = "enemy"

		move = true
	}
}

// доделать
func moveGhost(l *Level, enemy *Enemy) {
	maxAttempts := 100
	move := false

	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	room := l.Rooms[enemy.pos.Y/sectionHeight][enemy.pos.X/sectionWidth]

	for attempt := 0; attempt < maxAttempts && !move; attempt++ {

		newX := rand.Intn(room.Width) + room.X
		newY := rand.Intn(room.Height) + room.Y

		if l.Cells[newY][newX].iType != "floor" {
			continue
		}

		l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
		l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = symFloor
		l.Cells[enemy.pos.Y][enemy.pos.X].iType = "floor"

		enemy.pos.X = newX
		enemy.pos.Y = newY

		l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
		l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = enemy.symbol
		l.Cells[enemy.pos.Y][enemy.pos.X].iType = "enemy"

		move = true
	}
}

// доделать
func moveOgre(l *Level, enemy *Enemy, count int) {
	maxAttempts := 100
	move := false
	for attempt := 0; attempt < maxAttempts && !move; attempt++ {
		dir := rand.Intn(count)

		for step := 0; step < 2; step++ {
			newX := enemy.pos.X + directionData[dir].dx
			newY := enemy.pos.Y + directionData[dir].dy

			if l.Cells[newY][newX].iType != "floor" {
				continue
			}

			l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
			l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = symFloor
			l.Cells[enemy.pos.Y][enemy.pos.X].iType = "floor"

			enemy.pos.X = newX
			enemy.pos.Y = newY

			l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
			l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = enemy.symbol
			l.Cells[enemy.pos.Y][enemy.pos.X].iType = "enemy"

			move = true
		}
	}
}

// доделать
func moveSnake(l *Level, enemy *Enemy) {
	maxAttempts := 100
	move := false
	for attempt := 0; attempt < maxAttempts && !move; attempt++ {
		dir := rand.Intn(4) + 4

		newX := enemy.pos.X + directionData[dir].dx
		newY := enemy.pos.Y + directionData[dir].dy

		if l.Cells[newY][newX].iType != "floor" {
			continue
		}

		l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
		l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = symFloor
		l.Cells[enemy.pos.Y][enemy.pos.X].iType = "floor"

		enemy.pos.X = newX
		enemy.pos.Y = newY

		l.Cells[enemy.pos.Y][enemy.pos.X].enemy = enemy
		l.Cells[enemy.pos.Y][enemy.pos.X].Symbol = enemy.symbol
		l.Cells[enemy.pos.Y][enemy.pos.X].iType = "enemy"

		move = true
	}
}
