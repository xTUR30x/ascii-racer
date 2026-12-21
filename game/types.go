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
	Hairpin
	Blind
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

// WeatherRule: qué le hace un clima al juego. Los valores vacíos son neutros.
type WeatherRule struct {
	Description string                     // texto corto para el registro
	ByCategory  map[BattleCategory]float64 // multiplica los metros por categoría
	ByMove      map[*Move]float64          // multiplica los metros de movimientos concretos
	TiresMult   float64                    // multiplica el gasto de neumáticos (0 = neutro)
	BrakesMult  float64                    // multiplica el gasto de frenos (0 = neutro)
	HideInfo    bool                       // niebla: oculta la próxima sección
}

// Movement Context
type MovementContext struct {
	Section *Section
	Weather Weather
	Gap     float64
	Me      *CarState // el coche desde cuyo punto de vista se evalúa
	Rival   *CarState
	Rule    WeatherRule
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

// Counter Represents a counter-move that can be used against a rival's move.
type Counter struct {
	Label string
	Cut   func(c MovementContext, rival *Move) float64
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
	Counters    []Counter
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

// Circuit: una pista reutilizable
type Circuit struct {
	Name        string
	Sections    []*Section
	WeatherOdds map[Weather]float64 // pesos relativos, no hace falta que sumen 1
}

// Race Manager
type Race struct {
	Track        []*Section
	Circuit      *Circuit
	WeatherRules WeatherTable
	WeatherLeft  int
	Current      int
	Weather      Weather
	Gap          float64
	Player       *CarState
	Rival        *CarState
	RivalAI      *AIProfile
	Log          []string
}
