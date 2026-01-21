package domain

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

func createEnemy(enemyType string) *Enemy {
	enemy := &Enemy{
		pos:       Position{x: 0, y: 0},
		enemyType: enemyType,
	}
	switch enemyType {
	case Zombie:
		enemy.symbol = '🧟'
		enemy.health = 10
		enemy.agility = 10
		enemy.strength = 10
		enemy.hostility = 1
	case Vampire:
		enemy.symbol = '🧛'
		enemy.health = 10
		enemy.agility = 10
		enemy.strength = 10
		enemy.hostility = 1
	case Ghost:
		enemy.symbol = '👻'
		enemy.health = 10
		enemy.agility = 10
		enemy.strength = 10
		enemy.hostility = 1
	case Ogre:
		enemy.symbol = '👹'
		enemy.health = 10
		enemy.agility = 10
		enemy.strength = 10
		enemy.hostility = 1
	case SnakeMage:
		enemy.symbol = '🐍'
		enemy.health = 10
		enemy.agility = 10
		enemy.strength = 10
		enemy.hostility = 1
	}
	return enemy
}
