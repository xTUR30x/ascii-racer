package game

// ---------------------------- GAMEPLAY ATTRIBUTES ----------------------------

// Gap Constants
const (
	MaxGap   = 10.0
	CloseGap = 3.0
)

// Lanes
type Lane int

const (
	Left Lane = iota
	Right
)

// Battle Category
type BattleCategory int

const (
	Offensive BattleCategory = iota
	Defensive
	Technical
)

// Action Phases
type Phase int

const (
	Positioning Phase = iota
	Entry
	Apex
	Exit
)

// Weather Conditions
type Weather int

const (
	Sunny Weather = iota
	Rainy
	Windy
	Foggy
)

// ---------------------------- TRACK ATTRIBUTES ----------------------------

// Section Directions
type Direction int

const (
	DirStraight Direction = iota
	DirLeft
	DirRight
)

// Section Features
type SectionFeature int

const (
	Gutter SectionFeature = iota
	Banking
	Bumps
)

// Track Section
type Section struct {
	Name     string
	Dir      Direction
	Features []SectionFeature
	Length   float64
	Affinity map[BattleCategory]float64 // Affinity for each battle category
	Art      []string                   // ASCII art representation of the section
}

// ---------------------------- CAR ATTRIBUTES ----------------------------

// Battle Resources
type Resources struct {
	Tires  float64
	Brakes float64
}

// Car Stats
type CarStats struct {
	Offensive float64
	Defensive float64
	Technical float64
}

// Movement Context
type MovementContext struct {
	Section *Section
	Weather Weather
	Gap     float64
	Me      *CarState // el coche desde cuyo punto de vista se evalúa
	Rival   *CarState
}

// Movement Condition
type MovementCondition struct {
	Label string                       // texto para mostrar al jugador si está bloqueado
	Check func(c MovementContext) bool // recibe la situación, devuelve true/false
}

type MovementModifier struct {
	Label string                                          // texto para mostrar al jugador si está bloqueado
	Apply func(c MovementContext, meters float64) float64 // recibe la situación y la distancia, devuelve un valor modificado
}

// Movement
type Move struct {
	Name        string
	Category    BattleCategory
	Distance    float64
	Description string
	Cost        Resources
	Requires    []MovementCondition
	Modifiers   []MovementModifier
}

// Movesets by phase
type PhaseMoves map[Phase][]*Move

// Car
type Car struct {
	Name         string
	Speed        float64
	Style        BattleCategory
	Stats        CarStats
	MaxResources Resources
	Art          []string
	Moveset      map[string]PhaseMoves
}

// Car State
type CarState struct {
	Car       *Car
	Resources Resources
	Lane      Lane
}

// Race Manager
type Race struct {
	Track   []*Section
	Current int
	Weather Weather
	Gap     float64
	Player  *CarState
	Rival   *CarState
	RivalAI *AIProfile
	Log     []string
}
