package domain

const (
	Zombie    = "zombie"
	Vampire   = "vampire"
	Ghost     = "ghost"
	Ogre      = "ogre"
	SnakeMage = "snakemage"
)

const (
	symPlayer = '🦸'
	symFloor = '🟢'
	symWall = '🟥'
	symExit = '⏩'
	symZombie = '🧟'
	symVampire = '🧛'
	symGhost = '👻'
	symOgre = '👹'
	symSnake = '🐍'
	symPotHealth = '🧡'
	symPotAgility = '⚡'
	symPotStrength = '💪'
	symScrollHealth = '💓'
	symScrollAgility = '🎯'
	symScrollStrength = '🔩'
	symWeaponKnife = '🔪'
	symWeaponAxe = '🪓'
	symWeaponSword = '🗡'
	symFoodMeat = '🥩'
	symFoodApple = '🥖'
	symFoodBread = '🍎'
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
)

const (
	MenuState = iota
	PlayingState
	GameOverState
	PausedState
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
