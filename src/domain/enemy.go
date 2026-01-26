package domain

import "math/rand"

type Enemy struct {
	pos       Position
	enemyType string
	symbol    rune
	health    int
	agility   int
	strength  int
	hostility int
}

func createEnemy(enemyType string, level, x, y int) *Enemy {
	enemy := &Enemy{
		pos:       Position{X: x, Y: y},
		enemyType: enemyType,
	}
	switch enemyType {
	case Zombie:
		enemy.symbol = symZombie
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case Vampire:
		enemy.symbol = symVampire
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case Ghost:
		enemy.symbol = symGhost
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case Ogre:
		enemy.symbol = symOgre
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case SnakeMage:
		enemy.symbol = symSnake
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	}
	return enemy
}

func CreateRandomEnemy(level, x, y int) *Enemy {
	enemyTypes := []string{Zombie, Vampire, Ghost, Ogre, SnakeMage}
	randomType := enemyTypes[rand.Intn(len(enemyTypes))]
	return createEnemy(randomType, level, x, y)
}


func (l *Level) generateEnemies() {
	for _, room := range l.RoomsList {
		if room.StartRoom {
			continue
		}

		countEnemies := rand.Intn(5)
		if countEnemies == 0 {
			continue
		}

		added := 0
		maxAttempts := 100
		for attempt := 0; attempt < maxAttempts && added < countEnemies; attempt++ {
			enemyX := rand.Intn(room.Width) + room.X
			enemyY := rand.Intn(room.Height) + room.Y

			if l.Cells[enemyY][enemyX].iType != "floor" {
				continue
			}

			enemie := CreateRandomEnemy(l.Num, enemyX, enemyY)
			l.Cells[enemie.pos.Y][enemie.pos.X].enemy = enemie
			l.Cells[enemie.pos.Y][enemie.pos.X].Symbol = enemie.symbol
			l.Cells[enemie.pos.Y][enemie.pos.X].iType = "enemy"
			l.Enemies = append(l.Enemies, enemie)
			added++
		}
	}
}