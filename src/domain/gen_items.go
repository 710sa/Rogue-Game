package domain

import "math/rand"

func (l *Level) addItemToMap(item any) {
	var pos Position
	var sym rune
	var itemtype string

	switch i := item.(type) {
	case *Weapon:
		pos = i.Pos
		sym = i.Symbol
		itemtype = i.ItemType
	case *Food:
		pos = i.Pos
		sym = i.Symbol
		itemtype = i.ItemType
	case *Potion:
		pos = i.Pos
		sym = i.Symbol
		itemtype = i.ItemType
	case *Scroll:
		pos = i.Pos
		sym = i.Symbol
		itemtype = i.ItemType
	default:
		return
	}

	l.Cells[pos.Y][pos.X].Symbol = sym
	l.Cells[pos.Y][pos.X].IType = itemtype
}

func (l *Level) generateItems() {
	for _, room := range l.RoomsList {
		if room.StartRoom && l.CurrentComplexity != EASY {
			continue
		}

		var countItems int
		switch l.CurrentComplexity {
		case EASY:
			countItems = rand.Intn(6) + 1
		case NORMAL:
			countItems = rand.Intn(4) + 1
		case HARD:
			countItems = rand.Intn(3)
		}

		if countItems == 0 {
			continue
		}

		added := 0
		maxAttempts := 100
		for attempt := 0; attempt < maxAttempts && added < countItems; attempt++ {
			itemX := rand.Intn(room.Width) + room.X
			itemY := rand.Intn(room.Height) + room.Y

			if l.Cells[itemY][itemX].Symbol != symFloor {
				continue
			}

			newItem := CreateRandomItem(l.Num, itemX, itemY)
			l.Cells[itemY][itemX].Item = newItem
			l.Cells[itemY][itemX].IType = "item"
			l.addItemToMap(newItem)
			l.Items = append(l.Items, newItem)
			added++
		}
	}
}
