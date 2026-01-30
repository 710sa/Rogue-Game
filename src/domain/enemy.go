package domain

import (
	"math/rand"
)

type Enemy struct {
	Pos               Position
	EnemyType         string
	Symbol            rune
	Health            float32
	MaxHealth         float32
	Agility           int
	Strength          int
	Hostility         int
	FirstHit          bool // Для вампиров
	AttackCoolDown    bool // Для огра после атаки
	LastMove          int  //для змеи
	IsVisible         bool
	InvisibilityTimer int // Для призраков
	Hiding            bool
}

func createEnemy(enemyType string, x, y int) *Enemy {
	enemy := &Enemy{
		Pos:       Position{X: x, Y: y},
		EnemyType: enemyType,
	}
	switch enemyType {
	case Zombie:
		enemy.Symbol = symZombie
		enemy.MaxHealth = 50
		enemy.Health = 50
		enemy.Agility = 25
		enemy.Strength = 125
		enemy.Hostility = 4
	case Vampire:
		enemy.Symbol = symVampire
		enemy.MaxHealth = 50
		enemy.Health = 50
		enemy.Agility = 75
		enemy.Strength = 125
		enemy.Hostility = 6
		enemy.FirstHit = true
	case Ghost:
		enemy.Symbol = symGhost
		enemy.MaxHealth = 75
		enemy.Health = 75
		enemy.Agility = 75
		enemy.Strength = 25
		enemy.Hostility = 2
		enemy.InvisibilityTimer = 3
		enemy.IsVisible = true
	case Ogre:
		enemy.Symbol = symOgre
		enemy.MaxHealth = 150
		enemy.Health = 150
		enemy.Agility = 25
		enemy.Strength = 100
		enemy.Hostility = 4
		enemy.AttackCoolDown = false
	case SnakeMage:
		enemy.Symbol = symSnake
		enemy.MaxHealth = 100
		enemy.Health = 100
		enemy.Agility = 100
		enemy.Strength = 30
		enemy.Hostility = 6
		enemy.LastMove = -1
	case Mimic:
		symbols := []rune{
			symPotHealth, symPotAgility, symPotStrength,
			symScrollHealth, symScrollAgility, symScrollStrength,
			symWeaponKnife, symWeaponAxe, symWeaponSword,
			symFoodMeat, symFoodApple, symFoodBread,
		}
		enemy.Symbol = symbols[rand.Intn(len(symbols))]
		enemy.MaxHealth = 75
		enemy.Health = 75
		enemy.Agility = 75
		enemy.Strength = 25
		enemy.Hostility = 2
		enemy.Hiding = true
	}
	return enemy
}

func CreateRandomEnemy(x, y int) *Enemy {
	enemyTypes := []string{Zombie, Vampire, Ghost, Ogre, SnakeMage, Mimic}
	randomType := enemyTypes[rand.Intn(len(enemyTypes))]
	return createEnemy(randomType, x, y)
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
			if l.Cells[enemyY][enemyX].IType != "floor" {
				continue
			}
			enemie := CreateRandomEnemy(enemyX, enemyY)
			l.Cells[enemie.Pos.Y][enemie.Pos.X].Enemy = enemie
			l.Cells[enemie.Pos.Y][enemie.Pos.X].Symbol = enemie.Symbol
			l.Cells[enemie.Pos.Y][enemie.Pos.X].IType = "enemy"
			l.Enemies = append(l.Enemies, enemie)
			added++
		}
	}
}
