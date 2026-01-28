package domain

import "math/rand"

func (l *Level) addItemToMap(item any) {
	var pos Position
	var sym rune
	var itemtype string

	switch i := item.(type) {
	case *Weapon:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	case Food:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	case Potion:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	case Scroll:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	default:
		return
	}

	l.Cells[pos.Y][pos.X].Symbol = sym
	l.Cells[pos.Y][pos.X].iType = itemtype
}

func (l *Level) generateItems() {
	for _, room := range l.RoomsList {
		if room.StartRoom {
			continue
		}

		countItems := rand.Intn(3)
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
			l.Cells[itemY][itemX].item = newItem
			l.Cells[itemY][itemX].iType = "item"
			l.addItemToMap(newItem)
			l.Items = append(l.Items, newItem)
			added++
		}
	}
}
