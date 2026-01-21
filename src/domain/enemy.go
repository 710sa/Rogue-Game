package domain

import "math/rand"

const (
	Zombie    = "zombie"
	Vampire   = "vampire"
	Ghost     = "ghost"
	Ogre      = "ogre"
	SnakeMage = "snakemage"
)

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
		enemy.symbol = '🧟'
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case Vampire:
		enemy.symbol = '🧛'
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case Ghost:
		enemy.symbol = '👻'
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case Ogre:
		enemy.symbol = '👹'
		enemy.health = 10 * level
		enemy.agility = 10 * level
		enemy.strength = 10 * level
		enemy.hostility = 1
	case SnakeMage:
		enemy.symbol = '🐍'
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
