package datalayer

import "time"

type SaveGame struct {
	Meta     SaveMeta     `json:"meta"`
	Player   PlayerSave   `json:"player"`
	Level    LevelSave    `json:"level"`
	GameInfo GameInfoSave `json:"game_info"`
}

type SaveMeta struct {
	Version     string    `json:"version"`
	Timestamp   time.Time `json:"timestamp"`
	SaveName    string    `json:"save_name"`
	PlayTimeSec int       `json:"play_time_sec"`
	Seed        int64     `json:"seed,omitempty"`
}

type PlayerSave struct {
	Pos             PositionSave  `json:"pos"`
	Symbol          string        `json:"symbol"`
	MaxHealth       float32       `json:"max_health"`
	CurrentHealth   float32       `json:"current_health"`
	Strength        int           `json:"strength"`
	Agility         int           `json:"agility"`
	Backpack        InventorySave `json:"backpack"`
	CurrentWeapon   *WeaponSave   `json:"current_weapon,omitempty"`
	SheathWeapon    *WeaponSave   `json:"sheath_weapon,omitempty"`
	Gold            float32       `json:"gold"`
	Sleep           bool          `json:"sleep"`
	HealthBoosted   int           `json:"health_boosted,omitempty"`
	AgilityBoosted  int           `json:"agility_boosted,omitempty"`
	StrengthBoosted int           `json:"strength_boosted,omitempty"`
	Stats           StatsSave     `json:"stats"`
}

type EnemySave struct {
	Pos               PositionSave `json:"pos"`
	EnemyType         string       `json:"enemy_type"`
	Symbol            string       `json:"symbol"`
	Health            float32      `json:"health"`
	MaxHealth         float32      `json:"max_health"`
	Agility           int          `json:"agility"`
	Strength          int          `json:"strength"`
	Hostility         int          `json:"hostility"`
	FirstHit          bool         `json:"first_hit"`
	AttackCoolDown    bool         `json:"attack_cool_down"`
	LastMove          int          `json:"last_move"`
	IsVisible         bool         `json:"is_visible"`
	InvisibilityTimer int          `json:"invisibility_timer"`
	CurrentWeapon     *WeaponSave  `json:"current_weapon,omitempty"`
	Hiding            bool         `json:"hiding"`
}

type CellSave struct {
	IType          string      `json:"i_type"`
	Symbol         string      `json:"symbol"`
	EnemyIndex     int         `json:"enemy_index,omitempty"`
	Item           interface{} `json:"item,omitempty"`
	OriginalSymbol string      `json:"original_symbol,omitempty"`
	OriginalType   string      `json:"original_type,omitempty"`
}

type LevelSave struct {
	Width     int            `json:"width"`
	Height    int            `json:"height"`
	Num       int            `json:"num"`
	Rooms     [3][3]RoomSave `json:"rooms"`
	RoomsList []RoomSave     `json:"rooms_list"`
	Enemies   []EnemySave    `json:"enemies"`
	Cells     [][]CellSave   `json:"cells"`
	Items     []interface{}  `json:"items"`
	Corridors []CorridorSave `json:"corridors"`
	Messages  []string       `json:"messages,omitempty"`
}

type RoomSave struct {
	X         int             `json:"x"`
	Y         int             `json:"y"`
	Width     int             `json:"width"`
	Height    int             `json:"height"`
	SectorNum int             `json:"sector_num"`
	SectorX   int             `json:"sector_x"`
	SectorY   int             `json:"sector_y"`
	StartRoom bool            `json:"start_room"`
	Connected [4]int          `json:"connected"`
	Doors     [4]PositionSave `json:"doors"`
	Connect   bool            `json:"connect"`
	Visited   bool            `json:"visited"`
}

type CorridorSave struct {
	Points []PositionSave `json:"points"`
	Type   int            `json:"type"`
}

type PositionSave struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type ItemSave struct {
	Pos      PositionSave `json:"pos"`
	ItemType string       `json:"item_type"`
	SubType  string       `json:"sub_type"`
	Symbol   string       `json:"symbol"`
}

type WeaponSave struct {
	ItemSave
	Damage     float32 `json:"damage"`
	Durability int     `json:"durability"`
}

type FoodSave struct {
	ItemSave
	HealthBoost float32 `json:"health_boost"`
}

type PotionSave struct {
	ItemSave
	Boost    float32 `json:"boost"`
	Duration int     `json:"duration"`
}

type ScrollSave struct {
	ItemSave
	Boost float32 `json:"boost"`
}

type InventorySave struct {
	Weapons []WeaponSave `json:"weapons"`
	Food    []FoodSave   `json:"food"`
	Potions []PotionSave `json:"potions"`
	Scrolls []ScrollSave `json:"scrolls"`
}

type GameInfoSave struct {
	GameState    int `json:"game_state"`
	CurrentLevel int `json:"current_level"`
	Score        int `json:"score,omitempty"`
}

type StatsSave struct {
	Gold            float32 `json:"gold"`
	MaxLevel        int     `json:"maxlevel"`
	Frags           int     `json:"frags"`
	FoodUseCount    int     `json:"foodusecount"`
	ScrollUseCount  int     `json:"scrollusecount"`
	PotionsUseCount int     `json:"potionusecount"`
	PlayerHitsCount int     `json:"playerhitscount"`
	EnemyHitsCount  int     `json:"enemyhitscount"`
	StepsCount      int     `json:"stepscount"`
}
