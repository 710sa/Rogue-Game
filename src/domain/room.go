package domain

type Room struct {
	X, Y          int
	width, height int
	enemies       []*Enemy
	items         []any
}
