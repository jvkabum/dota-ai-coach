package dota

type GameState struct {
	Map       Map                `json:"map"`
	Player    Player             `json:"player"`
	Hero      Hero               `json:"hero"`
	Abilities map[string]Ability `json:"abilities"`
	Items     map[string]Item    `json:"items"`
}

type Map struct {
	Name                 string `json:"name"`
	MatchID              string `json:"matchid"`
	GameTime             int    `json:"game_time"`
	ClockTime            int    `json:"clock_time"`
	GameState            string `json:"game_state"`
	DayTime              bool   `json:"daytime"`
	NightstalkerNight    bool   `json:"nightstalker_night"`
	RadiantScore         int    `json:"radiant_score"`
	DireScore            int    `json:"dire_score"`
	WardPurchaseCooldown int    `json:"ward_purchase_cooldown"`
	Paused               bool   `json:"paused"`
	WinTeam              string `json:"win_team"`
}

type Player struct {
	TeamName       string `json:"team_name"`
	Name           string `json:"name"`
	Gold           int    `json:"gold"`
	GoldReliable   int    `json:"gold_reliable"`
	GoldUnreliable int    `json:"gold_unreliable"`
	Kills          int    `json:"kills"`
	Deaths         int    `json:"deaths"`
	Assists        int    `json:"assists"`
	LastHits       int    `json:"last_hits"`
	Denies         int    `json:"denies"`
	KillStreak     int    `json:"kill_streak"`
	GPM            int    `json:"gpm"`
	XPM            int    `json:"xpm"`
	WardsPurchased int    `json:"wards_purchased"`
	CampStacked    int    `json:"camp_stacked"`
	RunesActivated int    `json:"runes_activated"`
}

type Hero struct {
	Name            string `json:"name"`
	Level           int    `json:"level"`
	Health          int    `json:"health"`
	MaxHealth       int    `json:"max_health"`
	Mana            int    `json:"mana"`
	MaxMana         int    `json:"max_mana"`
	XPos            int    `json:"xpos"`
	YPos            int    `json:"ypos"`
	Alive           bool   `json:"alive"`
	RespawnSeconds  int    `json:"respawn_seconds"`
	BuybackCost     int    `json:"buyback_cost"`
	BuybackCooldown int    `json:"buyback_cooldown"`
	Stunned         bool   `json:"stunned"`
	Silenced        bool   `json:"silenced"`
	Disarmed        bool   `json:"disarmed"`
	Rooted          bool   `json:"rooted"`
	Hexed           bool   `json:"hexed"`
	Muted           bool   `json:"muted"`
	Break           bool   `json:"break"`
	Smoked          bool   `json:"smoked"`
	HasDebuff       bool   `json:"has_debuff"`
	AghanimsScepter bool   `json:"aghanims_scepter"`
	AghanimsShard   bool   `json:"aghanims_shard"`
	Talent1         bool   `json:"talent_1"`
	Talent2         bool   `json:"talent_2"`
	Talent3         bool   `json:"talent_3"`
	Talent4         bool   `json:"talent_4"`
	Talent5         bool   `json:"talent_5"`
	Talent6         bool   `json:"talent_6"`
	Talent7         bool   `json:"talent_7"`
	Talent8         bool   `json:"talent_8"`
	Facet           int    `json:"facet"` // Аспект
}

type Ability struct {
	Name          string `json:"name"`
	Level         int    `json:"level"`
	CanCast       bool   `json:"can_cast"`
	Cooldown      int    `json:"cooldown"`
	MaxCooldown   int    `json:"max_cooldown"`
	IsUltimate    bool   `json:"ultimate"`
	AbilityActive bool   `json:"ability_active"`
	Passive       bool   `json:"passive"`
}

type Item struct {
	Name         string `json:"name"`
	CanCast      bool   `json:"can_cast"`
	Cooldown     int    `json:"cooldown"`
	Charges      int    `json:"charges"`
	ContainsRune string `json:"contains_rune"`
	Passive      bool   `json:"passive"`
}
