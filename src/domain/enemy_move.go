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

func moveToPlayer(l *Level, en *Enemy) bool {
	move := false

	start := Position{
		X: en.pos.X,
		Y: en.pos.Y,
	}

	target := Position{
		X: l.Player.pos.X,
		Y: l.Player.pos.Y,
	}

	height, width := l.Height, l.Width

	q := NewQueue(height * width)
	q.enqueue(start)

	visit := make([][]bool, height)
	parentXY := make([][]Position, height)

	for y := 0; y < height; y++ {
		visit[y] = make([]bool, width)
		parentXY[y] = make([]Position, width)
	}

	visit[start.Y][start.X] = true
	found := false

	for !q.isEmpty() && !found {
		currentPos := q.dequeue()

		for i := 0; i < 4; i++ {
			coords := currentPos
			coords.X += directionData[i].dx
			coords.Y += directionData[i].dy

			if !visit[coords.Y][coords.X] && (l.Cells[coords.Y][coords.X].iType == "floor" || l.Cells[coords.Y][coords.X].iType == "player") {
				q.enqueue(coords)
				visit[coords.Y][coords.X] = true
				parentXY[coords.Y][coords.X].X = currentPos.X
				parentXY[coords.Y][coords.X].Y = currentPos.Y

				if coords.Y == target.Y && coords.X == target.X {
					found = true
				}
			}
		}
	}

	if visit[target.Y][target.X] {
		move = true
		coords := target
		for !(parentXY[coords.Y][coords.X].X == start.X && parentXY[coords.Y][coords.X].Y == start.Y) {
			oldX := coords.X
			oldY := coords.Y

			coords.X = parentXY[oldY][oldX].X
			coords.Y = parentXY[oldY][oldX].Y
		}

		l.Cells[start.Y][start.X].enemy = nil
		l.Cells[start.Y][start.X].Symbol = symFloor
		l.Cells[start.Y][start.X].iType = "floor"

		en.pos.X = coords.X
		en.pos.Y = coords.Y

		l.Cells[en.pos.Y][en.pos.X].enemy = en
		l.Cells[en.pos.Y][en.pos.X].Symbol = en.symbol
		l.Cells[en.pos.Y][en.pos.X].iType = "enemy"

	}

	return move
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

func inRoom(l *Level, enemy *Enemy) bool {
	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	room := l.Rooms[enemy.pos.Y/sectionHeight][enemy.pos.X/sectionWidth]

	var res bool = false

	if room != nil {
		if enemy.pos.Y >= room.Y && enemy.pos.X >= room.X && enemy.pos.Y < (room.Y+room.Height) && enemy.pos.X < (room.X+room.Width) {
			res = true
		}
	}
	return res
}

// доделать невидимость
func moveGhost(l *Level, enemy *Enemy) {
	maxAttempts := 100
	move := false

	if inRoom(l, enemy) {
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
	} else {
		moveZoAndVam(l, enemy, 4)
	}

}

func moveOgre(l *Level, enemy *Enemy, count int) {
	maxAttempts := 100
	move := false
	cntStep := 0

	if inRoom(l, enemy) {
		cntStep = 2
	} else {
		cntStep = 1
	}

	for attempt := 0; attempt < maxAttempts && !move; attempt++ {
		dir := rand.Intn(count)

		for step := 0; step < cntStep; step++ {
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

func moveSnake(l *Level, enemy *Enemy) {
	maxAttempts := 100
	move := false

	if inRoom(l, enemy) {
		for attempt := 0; attempt < maxAttempts && !move; attempt++ {
			dir := rand.Intn(4) + 4

			newX := enemy.pos.X + directionData[dir].dx
			newY := enemy.pos.Y + directionData[dir].dy

			if l.Cells[newY][newX].iType != "floor" || enemy.lastMove == dir {
				continue
			}

			enemy.lastMove = dir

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
	} else {
		moveZoAndVam(l, enemy, 4)
	}
}
