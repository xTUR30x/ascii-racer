package game

const (
	MinWear = 0.6 // con recursos a 0, el coche rinde al 60%
)

// Rock, paper siccors logic
func beats(a, b BattleCategory) bool {
	return (a == Offensive && b == Defensive) ||
		(a == Technical && b == Offensive) ||
		(a == Defensive && b == Technical)
}

// Resolves a battle between two moves, returning the winner and the distance covered
func resolve(player, rival Move) (winner int, meters float64) {
	switch {
	case beats(player.Category, rival.Category):
		return 1, player.Distance
	case beats(rival.Category, player.Category):
		return 2, rival.Distance
	default:
		return 0, 0
	}
}

// Returns the effective distance of a move based on the car's stats and affinity
func (s CarStats) For(c BattleCategory) float64 {
	switch c {
	case Offensive:
		return s.Offensive
	case Defensive:
		return s.Defensive
	case Technical:
		return s.Technical
	}
	return 1.0
}

// Builds the movement context for the player or rival, based on the current race state
func (r *Race) ContextFor(isPlayer bool) MovementContext {
	section := r.Track[r.Current]
	if isPlayer {
		return MovementContext{section, r.Weather, r.Gap, r.Player, r.Rival}
	}
	return MovementContext{section, r.Weather, -r.Gap, r.Rival, r.Player}
}

// Returns true if the move is available for the car in the given context
func Available(m *Move, c MovementContext) bool {
	if !c.Me.Resources.Covers(m.Cost) {
		return false
	}
	for _, cond := range m.Requires {
		if !cond.Check(c) {
			return false
		}
	}
	return true
}

// Returns the effective distance of a move based on the car's stats, affinity and wear
func wearFactor(p Phase, s *CarState) float64 {
	var cur, max float64
	switch p {
	case Entry:
		cur, max = s.Resources.Brakes, s.Car.MaxResources.Brakes
	case Apex, Exit:
		cur, max = s.Resources.Tires, s.Car.MaxResources.Tires
	default:
		return 1.0
	}
	if max <= 0 {
		return 1.0
	}
	return MinWear + (1-MinWear)*(cur/max)
}

// Returns the final distance of a move after applying all modifiers and wear
func FinalMeters(mv *Move, p Phase, c MovementContext) float64 {
	m := mv.Distance
	m *= c.Me.Car.Stats.For(mv.Category)
	m *= wearFactor(p, c.Me)
	if k, ok := c.Section.Affinity[mv.Category]; ok { // evita el bug del 0
		m *= k
	}
	for _, mod := range mv.Modifiers {
		m = mod.Apply(c, m)
	}
	return m
}
