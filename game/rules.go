package game

const MinWear = 0.6 // con recursos a 0, el coche rinde al 60%

func beats(a, b BattleCategory) bool {
	return (a == Offensive && b == Defensive) ||
		(a == Technical && b == Offensive) ||
		(a == Defensive && b == Technical)
}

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

// ContextFor construye el contexto para el jugador o para el rival
func (r *Race) ContextFor(isPlayer bool) MovementContext {
	section := r.Track[r.Current]
	if isPlayer {
		return MovementContext{Section: section, Weather: r.Weather, Gap: r.Gap,
			Me: r.Player, Rival: r.Rival, Rule: r.rule()}
	}
	return MovementContext{Section: section, Weather: r.Weather, Gap: -r.Gap,
		Me: r.Rival, Rival: r.Player, Rule: r.rule()}
}

func Available(m *Move, p Phase, c MovementContext) bool { return BlockReason(m, p, c) == "" }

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

// FinalMeters: metros reales de un movimiento en este contexto
func FinalMeters(mv *Move, p Phase, c MovementContext) float64 {
	if !allMet(mv.OnlyWhen, c) {
		return 0
	}
	m := mv.Distance
	m *= c.Me.Car.Stats.For(mv.Category)
	m *= wearFactor(p, c.Me)
	if k, ok := c.Section.Affinity[mv.Category]; ok {
		m *= k
	}
	for _, mod := range mv.Modifiers {
		m = mod.Apply(c, m)
	}
	for _, b := range c.Me.buffsFor(p, mv) {
		m += b.Meters
	}
	m *= c.Rule.MetersFor(mv) // clima: por categoría y por movimiento
	return m
}
