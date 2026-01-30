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
	dx := abs(player.Pos.X - enemy.Pos.X)
	dy := abs(player.Pos.Y - enemy.Pos.Y)
	return (dx == 1 && dy == 0) || (dx == 0 && dy == 1) || (enemy.EnemyType == SnakeMage && dx == 1 && dy == 1)
}

func agressiveRange(player *Player, enemy *Enemy) bool {
	var dist int = 0
	dist += abs(player.Pos.X - enemy.Pos.X)
	dist += abs(player.Pos.Y - enemy.Pos.Y)
	return dist <= enemy.Hostility
}

func moveToPlayer(l *Level, en *Enemy) bool {
	move := false

	start := Position{
		X: en.Pos.X,
		Y: en.Pos.Y,
	}

	target := Position{
		X: l.Player.Pos.X,
		Y: l.Player.Pos.Y,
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

			if !visit[coords.Y][coords.X] && (l.Cells[coords.Y][coords.X].IType == "floor" || l.Cells[coords.Y][coords.X].IType == "player") {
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

		l.Cells[start.Y][start.X].Enemy = nil
		l.Cells[start.Y][start.X].Symbol = symFloor
		l.Cells[start.Y][start.X].IType = "floor"

		en.Pos.X = coords.X
		en.Pos.Y = coords.Y

		l.Cells[en.Pos.Y][en.Pos.X].Enemy = en
		l.Cells[en.Pos.Y][en.Pos.X].Symbol = en.Symbol
		l.Cells[en.Pos.Y][en.Pos.X].IType = "enemy"

	}

	return move
}

func usualEnemyMove(level *Level, enemy *Enemy) {
	switch enemy.EnemyType {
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
	case Mimic:
		moveZoAndVam(level, enemy, 4)
	}
}

func moveZoAndVam(l *Level, enemy *Enemy, count int) {
	maxAttempts := 100
	move := false
	for attempt := 0; attempt < maxAttempts && !move; attempt++ {
		dir := rand.Intn(count)

		newX := enemy.Pos.X + directionData[dir].dx
		newY := enemy.Pos.Y + directionData[dir].dy

		if l.Cells[newY][newX].IType != "floor" {
			continue
		}

		l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = nil
		l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = symFloor
		l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "floor"

		enemy.Pos.X = newX
		enemy.Pos.Y = newY

		l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
		l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = enemy.Symbol
		l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "enemy"

		move = true
	}
}

func inRoom(l *Level, enemy *Enemy) bool {
	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	room := l.Rooms[enemy.Pos.Y/sectionHeight][enemy.Pos.X/sectionWidth]

	var res bool = false

	if room != nil {
		if enemy.Pos.Y >= room.Y && enemy.Pos.X >= room.X && enemy.Pos.Y < (room.Y+room.Height) && enemy.Pos.X < (room.X+room.Width) {
			res = true
		}
	}
	return res
}

func moveGhost(l *Level, enemy *Enemy) {
	maxAttempts := 100
	move := false

	if inRoom(l, enemy) {
		sectionWidth := l.Width / 3
		sectionHeight := l.Height / 3

		room := l.Rooms[enemy.Pos.Y/sectionHeight][enemy.Pos.X/sectionWidth]

		for attempt := 0; attempt < maxAttempts && !move; attempt++ {

			newX := rand.Intn(room.Width) + room.X
			newY := rand.Intn(room.Height) + room.Y

			if l.Cells[newY][newX].IType != "floor" {
				continue
			}

			l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
			l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = symFloor
			l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "floor"

			enemy.Pos.X = newX
			enemy.Pos.Y = newY

			l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
			l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = enemy.Symbol
			l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "enemy"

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
			newX := enemy.Pos.X + directionData[dir].dx
			newY := enemy.Pos.Y + directionData[dir].dy

			if l.Cells[newY][newX].IType != "floor" {
				continue
			}

			l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
			l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = symFloor
			l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "floor"

			enemy.Pos.X = newX
			enemy.Pos.Y = newY

			l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
			l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = enemy.Symbol
			l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "enemy"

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

			newX := enemy.Pos.X + directionData[dir].dx
			newY := enemy.Pos.Y + directionData[dir].dy

			if l.Cells[newY][newX].IType != "floor" || enemy.LastMove == dir {
				continue
			}

			enemy.LastMove = dir

			l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
			l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = symFloor
			l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "floor"

			enemy.Pos.X = newX
			enemy.Pos.Y = newY

			l.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = enemy
			l.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = enemy.Symbol
			l.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "enemy"

			move = true
		}
	} else {
		moveZoAndVam(l, enemy, 4)
	}
}
