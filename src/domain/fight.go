package domain

import (
	"fmt"
	"math/rand"
)

func attack(level *Level, enemy *Enemy, whoAttack string) {
	switch whoAttack {
	case PLAYER:
		if checkHit(level.Player, enemy, PLAYER) {
			damage := calculateDamage(level.Player, enemy, PLAYER)
			mes := fmt.Sprintf("Вы нанесли врагу %s %.f урона.", enemy.enemyType, damage)
			AddMessage(level, mes)

			enemy.health -= damage
		} else {
			mes := fmt.Sprintf("Вы промахнулись по врагу %s.", enemy.enemyType)
			AddMessage(level, mes)
		}
		if enemy.health <= 0 {
			gold := calculateLoot(enemy)
			mes := fmt.Sprintf("Вы убили %s и получили %.f золота", enemy.enemyType, gold)
			AddMessage(level, mes)

			level.Player.Gold += gold
			deleteEnemyFromMap(level, enemy)
		}
	case ENEMY:
		if checkHit(level.Player, enemy, ENEMY) {
			damage := calculateDamage(level.Player, enemy, ENEMY)

			if enemy.enemyType == Vampire {
				mes := fmt.Sprintf("Враг %s нанес вам %.f урона и понизил максимальное здоровье на 10 единиц.", enemy.enemyType, damage)
				AddMessage(level, mes)
			} else if enemy.enemyType == SnakeMage && level.Player.Sleep {
				mes := fmt.Sprintf("Враг %s нанес вам %.f урона и также усыпил вас на 1 ход.", enemy.enemyType, damage)
				AddMessage(level, mes)
			} else {
				mes := fmt.Sprintf("Враг %s нанес вам %.f урона.", enemy.enemyType, damage)
				AddMessage(level, mes)
			}

			level.Player.CurrentHealth -= damage
		} else {
			mes := fmt.Sprintf("%s промахнулся по вам.", enemy.enemyType)
			AddMessage(level, mes)
		}
	}
}

func removeFromSlice(slice []*Enemy, enemy *Enemy) []*Enemy {
	for i, v := range slice {
		if v.pos.X == enemy.pos.X && v.pos.Y == enemy.pos.Y {
			slice[i] = slice[len(slice)-1]
			return slice[:len(slice)-1]
		}
	}
	return slice
}

func deleteEnemyFromMap(level *Level, enemy *Enemy) { //удалить из сайла
	level.Cells[enemy.pos.Y][enemy.pos.X].item = nil
	level.Cells[enemy.pos.Y][enemy.pos.X].enemy = nil
	level.Cells[enemy.pos.Y][enemy.pos.X].iType = "floor"
	level.Cells[enemy.pos.Y][enemy.pos.X].Symbol = '🟢'

	level.Enemies = removeFromSlice(level.Enemies, enemy)
}

func calculateLoot(enemy *Enemy) float32 {
	var loot float32 = float32(rand.Intn(20)) + float32(enemy.agility)*0.2 + float32(enemy.strength)*0.5 + enemy.maxHealth*0.5
	return loot
}

func checkHit(player *Player, enemy *Enemy, whoAttack string) bool {
	hit := false
	var chance float32 = 70

	switch whoAttack {
	case PLAYER:
		chance += formulaHit(player.Agility, enemy.agility)
	case ENEMY:
		chance += formulaHit(enemy.agility, player.Agility)
	}

	if rand.Float32()*100 < chance {
		hit = true
	}
	return hit
}

func formulaHit(attackerAgility int, targetAgility int) float32 {
	return float32(attackerAgility-targetAgility-50) * 0.3
}

func calculateDamage(player *Player, enemy *Enemy, whoAttack string) float32 {
	var damage float32 = 0
	switch whoAttack {
	case PLAYER:
		if enemy.enemyType == Vampire && enemy.firstHit {
			enemy.firstHit = false
		} else {
			if player.CurrentWeapon == nil {
				damage += float32(30+player.Strength-50) * 0.3
			} else {
				damage += float32(player.CurrentWeapon.Damage) * float32(player.Strength+65) / 100
			}
		}

	case ENEMY:
		switch enemy.enemyType {
		case Vampire:
			player.MaxHealth -= 10
		case Ogre:
			if enemy.attackCoolDown {
				enemy.attackCoolDown = false
				return 0
			} else {
				enemy.attackCoolDown = true
			}
		case SnakeMage:
			if rand.Intn(100) < 15 {
				player.Sleep = true
			}
		}

		damage += float32(30+enemy.strength-50) * 0.3
	}

	return damage
}
