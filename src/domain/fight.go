package domain

import (
	"fmt"
	"math/rand"
)

func attack(level *Level, enemy *Enemy, whoAttack string, gm *Game) {
	switch whoAttack {
	case PLAYER:
		if checkHit(level.Player, enemy, PLAYER) {
			level.Player.Stats.PlayerHitsCount++
			damage := calculateDamage(level.Player, enemy, PLAYER)
			mes := fmt.Sprintf("Вы нанесли врагу %s %.f урона.", enemy.EnemyType, damage)
			AddMessage(level, mes)

			enemy.Health -= damage
		} else {
			mes := fmt.Sprintf("Вы промахнулись по врагу %s.", enemy.EnemyType)
			AddMessage(level, mes)
		}
		if enemy.Health <= 0 {
			gold := calculateLoot(enemy)
			mes := fmt.Sprintf("Вы убили %s и получили %.f золота", enemy.EnemyType, gold)
			AddMessage(level, mes)

			level.Player.Gold += gold
			level.Player.Stats.Gold += gold
			level.Player.Stats.Frags++
			deleteEnemyFromMap(level, enemy)
		}
	case ENEMY:
		if checkHit(level.Player, enemy, ENEMY) {
			level.Player.Stats.EnemyHitsCount++
			damage := calculateDamage(level.Player, enemy, ENEMY)

			if enemy.EnemyType == Vampire {
				mes := fmt.Sprintf("Враг %s нанес вам %.f урона и понизил максимальное здоровье на 10 единиц.", enemy.EnemyType, damage)
				AddMessage(level, mes)
			} else if enemy.EnemyType == SnakeMage && level.Player.Sleep {
				mes := fmt.Sprintf("Враг %s нанес вам %.f урона и также усыпил вас на 1 ход.", enemy.EnemyType, damage)
				AddMessage(level, mes)
			} else {
				mes := fmt.Sprintf("Враг %s нанес вам %.f урона.", enemy.EnemyType, damage)
				AddMessage(level, mes)
			}

			level.Player.CurrentHealth -= damage
			if level.Player.CurrentHealth <= 0 {
				gm.GameOver()
			}
		} else {
			mes := fmt.Sprintf("%s промахнулся по вам.", enemy.EnemyType)
			AddMessage(level, mes)
		}
	}
}

func removeFromSlice(slice []*Enemy, enemy *Enemy) []*Enemy {
	for i, v := range slice {
		if v.Pos.X == enemy.Pos.X && v.Pos.Y == enemy.Pos.Y {
			slice[i] = slice[len(slice)-1]
			return slice[:len(slice)-1]
		}
	}
	return slice
}

func deleteEnemyFromMap(level *Level, enemy *Enemy) { //удалить из сайла
	level.Cells[enemy.Pos.Y][enemy.Pos.X].Item = nil
	level.Cells[enemy.Pos.Y][enemy.Pos.X].Enemy = nil
	level.Cells[enemy.Pos.Y][enemy.Pos.X].IType = "floor"
	level.Cells[enemy.Pos.Y][enemy.Pos.X].Symbol = symFloor

	level.Enemies = removeFromSlice(level.Enemies, enemy)
}

func calculateLoot(enemy *Enemy) float32 {
	var loot float32 = float32(rand.Intn(20)) + float32(enemy.Agility)*0.2 + float32(enemy.Strength)*0.5 + enemy.MaxHealth*0.5
	return loot
}

func checkHit(player *Player, enemy *Enemy, whoAttack string) bool {
	hit := false
	var chance float32 = 70

	switch whoAttack {
	case PLAYER:
		chance += formulaHit(player.Agility, enemy.Agility)
	case ENEMY:
		chance += formulaHit(enemy.Agility, player.Agility)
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
		if enemy.EnemyType == Vampire && enemy.FirstHit {
			enemy.FirstHit = false
		} else {
			if player.CurrentWeapon == nil {
				damage += float32(30+player.Strength-50) * 0.3
			} else {
				damage += float32(player.CurrentWeapon.Damage) * float32(player.Strength+65) / 100
			}
		}

	case ENEMY:
		switch enemy.EnemyType {
		case Vampire:
			player.MaxHealth -= 10
		case Ogre:
			if enemy.AttackCoolDown {
				enemy.AttackCoolDown = false
				return 0
			} else {
				enemy.AttackCoolDown = true
			}
		case SnakeMage:
			if rand.Intn(100) < 15 {
				player.Sleep = true
			}
		}

		damage += float32(30+enemy.Strength-50) * 0.3
	}

	return damage
}
