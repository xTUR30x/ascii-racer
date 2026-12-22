package game

import (
	"fmt"
	"math"
	"slices"
)

// Has indica si la sección tiene un rasgo
func (s *Section) Has(f SectionFeature) bool {
	for _, x := range s.Features {
		if x == f {
			return true
		}
	}
	return false
}

// CutAgainst: si el rival usa 'target' estando cerca, le quita 'meters'
func CutAgainst(label string, target *Move, meters float64) Counter {
	return Counter{
		Label: label,
		Cut: func(c MovementContext, rival *Move) float64 {
			if rival == target && math.Abs(c.Gap) <= CloseGap {
				return meters
			}
			return 0
		},
	}
}

// BonusOnFeature multiplica los metros si la sección tiene ese rasgo
func BonusOnFeature(f SectionFeature, factor float64) MovementModifier {
	return MovementModifier{
		Label: "Bonus de sección",
		Apply: func(c MovementContext, m float64) float64 {
			if c.Section.Has(f) {
				return m * factor
			}
			return m
		},
	}
}

// WeatherBonus multiplica los metros si hay ese clima
func WeatherBonus(w Weather, factor float64) MovementModifier {
	return MovementModifier{
		Label: "Efecto del clima",
		Apply: func(c MovementContext, m float64) float64 {
			if c.Weather == w {
				return m * factor
			}
			return m
		},
	}
}

// ---- Modificadores genéricos ----

// BonusIf suma metros si se cumplen todas las condiciones
func BonusIf(label string, meters float64, conds ...MovementCondition) MovementModifier {
	return MovementModifier{Label: label, Apply: func(c MovementContext, m float64) float64 {
		if allMet(conds, c) {
			return m + meters
		}
		return m
	}}
}

// ScaleIf multiplica los metros si se cumplen todas las condiciones
func ScaleIf(label string, factor float64, conds ...MovementCondition) MovementModifier {
	return MovementModifier{Label: label, Apply: func(c MovementContext, m float64) float64 {
		if allMet(conds, c) {
			return m * factor
		}
		return m
	}}
}

// ---- Buffs, bloqueos y protecciones ----

func (s *CarState) buffsFor(p Phase, m *Move) []Buff {
	var out []Buff
	for _, b := range s.Buffs {
		if b.Phase == p && (b.Match == nil || b.Match(m)) {
			out = append(out, b)
		}
	}
	return out
}

// dropBuffs: al terminar una fase se descartan los buffs de esa fase
func (s *CarState) dropBuffs(p Phase) {
	kept := s.Buffs[:0]
	for _, b := range s.Buffs {
		if b.Phase != p {
			kept = append(kept, b)
		}
	}
	s.Buffs = kept
}

func (s *CarState) lockOn(p Phase, m *Move) (int, bool) {
	for _, l := range s.Locks {
		if l.Phase == p && l.Move == m {
			return l.Left, true
		}
	}
	return 0, false
}

// tickLocks: pasa un turno de esa fase y retira los bloqueos agotados
func (s *CarState) tickLocks(p Phase) {
	kept := s.Locks[:0]
	for _, l := range s.Locks {
		if l.Phase == p {
			l.Left--
		}
		if l.Left > 0 {
			kept = append(kept, l)
		}
	}
	s.Locks = kept
}

// adjust: un recargo siempre se suma; un descuento solo reduce un gasto (nunca lo convierte en recuperación)
func adjust(cost, delta float64) float64 {
	if delta >= 0 {
		return cost + delta
	}
	if cost <= 0 {
		return cost
	}
	return math.Max(0, cost+delta)
}

// CostFor: coste real = clima + buffs
func CostFor(m *Move, p Phase, c MovementContext) Resources {
	if m.BasicMove {
		return Resources{}
	}
	cost := EffectiveCost(m, c.Rule)
	for _, rule := range m.CostIf {
		if allMet(rule.When, c) {
			cost.Tires = adjust(cost.Tires, rule.Delta.Tires)
			cost.Brakes = adjust(cost.Brakes, rule.Delta.Brakes)
		}
	}
	return cost
}

func OfCategory(cat BattleCategory) func(*Move) bool {
	return func(m *Move) bool { return m.Category == cat }
}

func buffEffect(label string, toRival bool, b Buff) MoveEffect {
	b.Label = label
	return MoveEffect{Label: label, Apply: func(c MovementContext) {
		target := c.Me
		if toRival {
			target = c.Rival
		}
		target.Buffs = append(target.Buffs, b)
	}}
}

// NextMove: tu próximo movimiento de la fase p (que cumpla match) recibe metros y/o cambio de coste
func NextMove(label string, p Phase, match func(*Move) bool, meters float64, cost Resources) MoveEffect {
	return buffEffect(label, false, Buff{Phase: p, Match: match, Meters: meters, Cost: cost})
}

// Hinder: lo mismo, pero para el próximo movimiento del RIVAL
func Hinder(label string, p Phase, match func(*Move) bool, meters float64, cost Resources) MoveEffect {
	return buffEffect(label, true, Buff{Phase: p, Match: match, Meters: meters, Cost: cost})
}

// guarded: ¿el rival es inmune a los efectos de mi movimiento?
func guarded(c MovementContext) bool {
	a, d := c.MyMove, c.RivalMove
	if a == nil || d == nil || pierces(a, d) {
		return false
	}
	return slices.Contains(d.Immune, a.Type)
}

// LockRivalMove: el movimiento que el rival acaba de usar queda bloqueado 'turns' turnos de la fase p
func LockRivalMove(label string, p Phase, turns int) MoveEffect {
	return MoveEffect{Label: label, Apply: func(c MovementContext) {
		if guarded(c) || c.RivalMove == nil || c.RivalMove.BasicMove {
			return
		}
		c.Rival.Locks = append(c.Rival.Locks, Lock{Move: c.RivalMove, Phase: p, Left: turns})
	}}
}

// ---- Carriles ----

func MoveToRivalLane() MoveEffect {
	return MoveEffect{Label: "se coloca en el carril del rival",
		Apply: func(c MovementContext) { c.Me.Lane = c.Rival.Lane }}
}

// MoveToSide: te colocas en el interior o exterior (si vas detrás, solo si el rival no lo ocupa)
func MoveToSide(side Side) MoveEffect {
	label := "toma el interior"
	if side == Outside {
		label = "toma el exterior"
	}
	return MoveEffect{Label: label, Apply: func(c MovementContext) {
		l, ok := SideLane(c.Section, side)
		if ok && (c.Gap < 0 || c.Rival.Lane != l) {
			c.Me.Lane = l
		}
	}}
}

func SwapLanes() MoveEffect {
	return MoveEffect{Label: "los coches intercambian carril",
		Apply: func(c MovementContext) { c.Me.Lane, c.Rival.Lane = c.Rival.Lane, c.Me.Lane }}
}

// CancelChaseBonus: se mantiene igual que antes
func CancelChaseBonus(label string) Counter {
	return Counter{Label: label, Cut: func(c MovementContext, rival *Move) float64 {
		if c.Gap >= 0 || rival.ChaseBonus == 0 {
			return 0
		}
		if !allMet(rival.ChaseWhen, c.Flip()) { // ¿el rival cobraba el bono este turno?
			return 0
		}
		return rival.ChaseBonus
	}}
}

// FlipLane: cambias de carril, solo si el rival no está ya en el otro
func FlipLane() MoveEffect {
	return MoveEffect{Label: "cambia de carril", Apply: func(c MovementContext) {
		if c.Rival.Lane != 1-c.Me.Lane {
			c.Me.Lane = 1 - c.Me.Lane
		}
	}}
}

// OfType: predicado por tipo, igual que OfCategory
func OfType(ts ...MoveType) func(*Move) bool {
	return func(m *Move) bool { return slices.Contains(ts, m.Type) }
}

// ---- Información oculta ----

// Conceal: este coche queda oculto para el rival durante 'turns' duelos
// (solo cuenta mientras vaya detrás)
func Conceal(label string, turns int) MoveEffect {
	return MoveEffect{Label: label, Apply: func(c MovementContext) { c.Me.Concealed = turns }}
}

// El jugador no ve al rival: el rival lo oculta y va detrás del jugador
func (r *Race) playerBlinded() bool { return r.Rival.Concealed > 0 && r.Gap < 0 }

// La IA no ve al jugador: el jugador lo oculta y va detrás
func (r *Race) rivalBlinded() bool { return r.Player.Concealed > 0 && r.Gap > 0 }

// gapText: el gap para el registro ("???" si no se ve)
func (r *Race) gapText() string {
	if r.playerBlinded() {
		return "???"
	}
	return fmt.Sprintf("%+.1f m", r.Gap)
}
