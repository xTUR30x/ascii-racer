package game

import (
	"fmt"
	"math"
)

func SectionHas(f SectionFeature) MovementCondition {
	return MovementCondition{
		Label: "Sección no apta",
		Check: func(c MovementContext) bool { return c.Section.Has(f) },
	}
}

func IsBehind() MovementCondition {
	return MovementCondition{
		Label: "Debes ir detrás",
		Check: func(c MovementContext) bool { return c.Gap > 0 },
	}
}

func IsLeading() MovementCondition {
	return MovementCondition{
		Label: "Debes ir líder",
		Check: func(c MovementContext) bool { return c.Gap < 0 },
	}
}

func IsClose() MovementCondition {
	return MovementCondition{
		Label: "Rival cerca (3 m)",
		Check: func(c MovementContext) bool { return math.Abs(c.Gap) <= CloseGap },
	}
}

// GapBetween: vas detrás, a una distancia entre lo y hi metros
func GapBetween(lo, hi float64) MovementCondition {
	return MovementCondition{
		Label: fmt.Sprintf("A %.0f-%.0f m detrás", lo, hi),
		Check: func(c MovementContext) bool { return c.Gap >= lo && c.Gap <= hi },
	}
}

func DriveIn(ds ...DriveTrain) MovementCondition {
	return MovementCondition{
		Label: "Tracción no válida",
		Check: func(c MovementContext) bool {
			for _, d := range ds {
				if c.Me.Car.DriveTrain == d {
					return true
				}
			}
			return false
		},
	}
}

type Side int

const (
	Inside Side = iota
	Outside
)

// SideLane: el carril interior o exterior de una sección (ok=false si es recta)
func SideLane(s *Section, side Side) (Lane, bool) {
	in, ok := InsideLane(s)
	if !ok {
		return Left, false
	}
	if side == Inside {
		return in, true
	}
	return 1 - in, true
}

func HasSide(side Side) MovementCondition {
	label := "Necesitas interior"
	if side == Outside {
		label = "Necesitas exterior"
	}
	return MovementCondition{Label: label, Check: func(c MovementContext) bool {
		l, ok := SideLane(c.Section, side)
		return ok && c.Me.Lane == l
	}}
}

func RivalNotOn(side Side) MovementCondition {
	return MovementCondition{Label: "Rival en ese lado", Check: func(c MovementContext) bool {
		l, ok := SideLane(c.Section, side)
		return ok && c.Rival.Lane != l
	}}
}

// RivalMoveIs: mira el movimiento que usa el rival (solo funciona al resolver el duelo)
func RivalMoveIs(label string, pred func(*Move) bool) MovementCondition {
	return MovementCondition{Label: label, Check: func(c MovementContext) bool {
		return c.RivalMove != nil && pred(c.RivalMove)
	}}
}

func allMet(conds []MovementCondition, c MovementContext) bool {
	for _, cond := range conds {
		if !cond.Check(c) {
			return false
		}
	}
	return true
}

// UsedLast: el último movimiento que usaste en la fase p cumple pred
func UsedLast(p Phase, pred func(*Move) bool) MovementCondition {
	return MovementCondition{Label: "Sin combo previo", Check: func(c MovementContext) bool {
		m := c.Me.Last[p]
		return m != nil && pred(m)
	}}
}

// OtherLaneFree: el otro carril no lo ocupa el rival
func OtherLaneFree() MovementCondition {
	return MovementCondition{Label: "Carril ocupado", Check: func(c MovementContext) bool {
		return c.Rival.Lane == c.Me.Lane
	}}
}

func (c MovementContext) Flip() MovementContext {
	return MovementContext{Section: c.Section, Weather: c.Weather, Gap: -c.Gap,
		Me: c.Rival, Rival: c.Me, Rule: c.Rule,
		MyMove: c.RivalMove, RivalMove: c.MyMove,
		Blinded: false}
}
