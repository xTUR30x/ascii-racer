package game

import "math/rand"

// AIProfile describe cómo decide el rival.
type AIProfile struct {
	Name         string
	Weights      map[BattleCategory]float64 // peso de cada categoría al elegir movimiento
	InsideChance float64                    // 0.0 = siempre exterior, 1.0 = siempre interior
}

// Perfiles disponibles
var (
	// Cada movimiento disponible tiene la misma probabilidad
	AIRandom = &AIProfile{
		Name:         "Aleatorio",
		Weights:      map[BattleCategory]float64{Offensive: 1, Defensive: 1, Technical: 1},
		InsideChance: 0.5,
	}
	// Prioriza ofensivos y siempre ataca por el interior
	AIOffensive = &AIProfile{
		Name:         "Ofensivo",
		Weights:      map[BattleCategory]float64{Offensive: 6, Defensive: 1, Technical: 2},
		InsideChance: 1.0,
	}
	// Prioriza defensivos y siempre va por el exterior
	AIDefensive = &AIProfile{
		Name:         "Defensivo",
		Weights:      map[BattleCategory]float64{Offensive: 1, Defensive: 6, Technical: 2},
		InsideChance: 0.0,
	}
	// Prioriza técnicos y es indiferente al carril
	AITechnical = &AIProfile{
		Name:         "Técnico",
		Weights:      map[BattleCategory]float64{Offensive: 1, Defensive: 2, Technical: 6},
		InsideChance: 0.5,
	}
)

// Pick elige un movimiento de la lista, con probabilidad proporcional al peso de su categoría
func (a *AIProfile) Pick(moves []*Move) *Move {
	total := 0.0
	for _, m := range moves {
		total += a.Weights[m.Category]
	}
	if total <= 0 { // pesos a 0: elige al azar
		return moves[rand.Intn(len(moves))]
	}
	roll := rand.Float64() * total
	for _, m := range moves {
		roll -= a.Weights[m.Category]
		if roll < 0 {
			return m
		}
	}
	return moves[len(moves)-1]
}

// Lane elige carril según la probabilidad de ir por el interior
func (a *AIProfile) Lane(inside Lane) Lane {
	if rand.Float64() < a.InsideChance {
		return inside
	}
	return 1 - inside
}

// ai devuelve el perfil del rival (Aleatorio si no se ha asignado ninguno)
func (r *Race) ai() *AIProfile {
	if r.RivalAI == nil {
		return AIRandom
	}
	return r.RivalAI
}
