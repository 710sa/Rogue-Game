package domain

const (
	Zombie    = "zombie"
	Vampire   = "vampire"
	Ghost     = "ghost"
	Ogre      = "ogre"
	SnakeMage = "snakemage"
	Mimic     = "mimic"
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
	symMimic          = '🦈'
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
	symFoodApple      = '🍎'
	symFoodBread      = '🥖'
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
	RIGHT_TO_TOP_CORRIDOR  = 4
)

const (
	PLAYER = "PLAYER"
	ENEMY  = "ENEMY"
)

const (
	floorT = iota
	wallT
	enemyT
	itemT
	endT
)

const (
	EASY   = "EASY"
	NORMAL = "NORMAL"
	HARD   = "HARD"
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
	MainMenu = iota
	PauseMenu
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
	PotionHealth   = "addhealthpotion"
	PotionAgility  = "addagilitypotion"
	PotionStrength = "addstrengthpotion"
)

const (
	ScrollHealth   = "addhealthscroll"
	ScrollAgility  = "addagilityscroll"
	ScrollStrength = "addstrengthscroll"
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
