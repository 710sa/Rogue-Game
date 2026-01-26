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
	pos            Position
	enemyType      string
	symbol         rune
	health         float32
	maxHealth      float32
	agility        int
	strength       int
	hostility      int
	firstHit       bool // Для вампиров
	attackCoolDown bool // Для огра после атаки
	//teleport       int  // Для призраков
	//invisibility   int  // Для призраков
	//moveTwoCells   int  // Для огра
}

func createEnemy(enemyType string, level, x, y int) *Enemy {
	enemy := &Enemy{
		pos:       Position{X: x, Y: y},
		enemyType: enemyType,
	}
	switch enemyType {
	case Zombie:
		enemy.symbol = '🧟'
		enemy.health = 50
		enemy.agility = 25
		enemy.strength = 125
		enemy.hostility = 2
	case Vampire:
		enemy.symbol = '🧛'
		enemy.health = 50
		enemy.agility = 75
		enemy.strength = 125
		enemy.hostility = 3
		enemy.firstHit = true
	case Ghost:
		enemy.symbol = '👻'
		enemy.health = 75
		enemy.agility = 75
		enemy.strength = 25
		enemy.hostility = 1
	case Ogre:
		enemy.symbol = '👹'
		enemy.health = 150
		enemy.agility = 25
		enemy.strength = 100
		enemy.hostility = 2
		enemy.attackCoolDown = false
	case SnakeMage:
		enemy.symbol = '🐍'
		enemy.health = 100
		enemy.agility = 100
		enemy.strength = 30
		enemy.hostility = 3
	}
	return enemy
}

func CreateRandomEnemy(level, x, y int) *Enemy {
	enemyTypes := []string{Zombie, Vampire, Ghost, Ogre, SnakeMage}
	randomType := enemyTypes[rand.Intn(len(enemyTypes))]
	return createEnemy(randomType, level, x, y)
}
