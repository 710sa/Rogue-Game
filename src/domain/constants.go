package domain

const (
	Zombie    = "zombie"
	Vampire   = "vampire"
	Ghost     = "ghost"
	Ogre      = "ogre"
	SnakeMage = "snakemage"
)

const (
	symPlayer         = '🦸'
	symFloor          = '🟢'
	symWall           = '🟥'
	symExit           = '⏩'
	symZombie         = '🧟'
	symVampire        = '🧛'
	symGhost          = '👻'
	symOgre           = '👹'
	symSnake          = '🐍'
	symPotHealth      = '🧡'
	symPotAgility     = '⚡'
	symPotStrength    = '💪'
	symScrollHealth   = '💓'
	symScrollAgility  = '🎯'
	symScrollStrength = '🔩'
	symWeaponKnife    = '🔪'
	symWeaponAxe      = '🪓'
	symWeaponSword    = '🗡'
	symFoodMeat       = '🥩'
	symFoodApple      = '🥖'
	symFoodBread      = '🍎'
)

const (
	maxRooms               = 4
	roomChance             = 0.5
	TOP                    = 0
	RIGHT                  = 1
	BOTTOM                 = 2
	LEFT                   = 3
	LEFT_TO_RIGHT_CORRIDOR = 0
	LEFT_TURN_CORRIDOR     = 1
	RIGHT_TURN_CORRIDOR    = 2
	TOP_TO_BOTTOM_CORRIDOR = 3
)

const (
	floor = iota
	wall
	enemy
	item
	end
)

const (
	MenuState = iota
	PlayingState
	GameOverState
	PausedState
	EndLevel
	EndGame
)

const (
	PLAYER = "PLAYER"
	ENEMY  = "ENEMY"
)

const (
	itemWeapon = "weapon"
	itemFood   = "food"
	itemPotion = "potion"
	itemScroll = "scroll"
)

const (
	weaponKnife = "knife"
	weaponAxe   = "axe"
	weaponSword = "sword"
)

const (
	foodMeat  = "meat"
	foodApple = "apple"
	foodBread = "bread"
)

const (
	potionHealth   = "addhealthpotion"
	potionAgility  = "addagilitypotion"
	potionStrength = "addstrengthpotion"
)

const (
	scrollHealth   = "addhealthscroll"
	scrollAgility  = "addagilityscroll"
	scrollStrength = "addstrengthscroll"
)

var directionData = [8]struct {
	dx, dy int
	str    string
}{
	{0, -1, "UP"},
	{0, 1, "DOWN"},
	{-1, 0, "LEFT"},
	{1, 0, "RIGHT"},
	{-1, -1, "UP_LEFT"},
	{1, -1, "UP_RIGHT"},
	{-1, 1, "DOWN_LEFT"},
	{1, 1, "DOWN_RIGHT"},
}
