package game

import (
	"fmt"
	"math"
	"slices"
)

type DuelResult struct {
	Winner               int     // 0 = empate, 1 = jugador, 2 = rival
	Meters               float64 // metros netos aplicados
	Notes                []string
	PCtx, RCtx           MovementContext // fotos previas, para los efectos
	PAnnulled, RAnnulled bool            // el movimiento de ese coche fue anulado
}

func pierces(a, d *Move) bool { return slices.Contains(a.Pierces, d.Category) }

// wins: ¿a vence a b? (categoría normal, o porque a atraviesa la categoría de b)
func wins(a, b *Move) bool {
	return beats(a.Category, b.Category) || pierces(a, b)
}

// nullifies: ¿el movimiento a (con su contexto c) anula el del rival?
func nullifies(a *Move, c MovementContext) bool {
	return len(a.Nullifies) > 0 && allMet(a.Nullifies, c)
}

// hitOn: metros que el movimiento a le quita al rival este turno
func hitOn(a *Move, c MovementContext) float64 {
	if a.Hit == 0 || !allMet(a.OnlyWhen, c) || guarded(c) {
		return 0
	}
	return a.Hit
}

func counterCut(defender *Move, dc MovementContext, attacker *Move) (float64, string) {
	total, label := 0.0, ""
	for _, c := range defender.Counters {
		if cut := c.Cut(dc, attacker); cut > 0 {
			total += cut
			label = c.Label
		}
	}
	return total, label
}

func (r *Race) ResolveDuel(p Phase, pm, rm *Move) DuelResult {
	pc, rc := r.ContextFor(true), r.ContextFor(false)
	pc.MyMove, pc.RivalMove = pm, rm
	rc.MyMove, rc.RivalMove = rm, pm

	res := DuelResult{PCtx: pc, RCtx: rc,
		PAnnulled: nullifies(rm, rc), RAnnulled: nullifies(pm, pc)}

	pMeters, rMeters := FinalMeters(pm, p, pc), FinalMeters(rm, p, rc)
	if pm.BasicMove {
		pMeters = pm.Distance
	}
	if rm.BasicMove {
		rMeters = rm.Distance
	}

	// Anulaciones
	if res.PAnnulled {
		pMeters = 0
		res.Notes = append(res.Notes, rm.Name+" anula "+pm.Name)
	}
	if res.RAnnulled {
		rMeters = 0
		res.Notes = append(res.Notes, pm.Name+" anula "+rm.Name)
	}
	// Golpes (un movimiento anulado no golpea)
	if !res.PAnnulled {
		if h := hitOn(pm, pc); h > 0 {
			rMeters = math.Max(rMeters-h, 0)
			res.Notes = append(res.Notes, fmt.Sprintf("%s: rival -%.1f m", pm.Name, h))
		}
	}
	if !res.RAnnulled {
		if h := hitOn(rm, rc); h > 0 {
			pMeters = math.Max(pMeters-h, 0)
			res.Notes = append(res.Notes, fmt.Sprintf("%s: tú -%.1f m", rm.Name, h))
		}
	}

	r.Player.Spend(CostFor(pm, p, pc))
	r.Rival.Spend(CostFor(rm, p, rc))

	if pm.BasicMove || rm.BasicMove || pm.Unblockable || rm.Unblockable ||
		res.PAnnulled || res.RAnnulled {
		return r.resolveDirect(res, pMeters, rMeters)
	}

	switch {
	case wins(pm, rm):
		meters := pMeters
		if !pierces(pm, rm) {
			if cut, label := counterCut(rm, rc, pm); cut > 0 {
				meters = math.Max(meters-cut, 0)
				res.Notes = append(res.Notes, fmt.Sprintf("%s %.1f m", label, cut))
			}
		}
		res.Winner, res.Meters = 1, meters
		r.Gap -= meters
	case wins(rm, pm):
		meters := rMeters
		if !pierces(rm, pm) {
			if cut, label := counterCut(pm, pc, rm); cut > 0 {
				meters = math.Max(meters-cut, 0)
				res.Notes = append(res.Notes, fmt.Sprintf("%s %.1f m", label, cut))
			}
		}
		res.Winner, res.Meters = 2, meters
		r.Gap += meters
	}
	r.Gap = clamp(r.Gap, -MaxGap, MaxGap)
	return res
}

// resolveDirect: sin comparar categorías, los dos movimientos se aplican enteros
func (r *Race) resolveDirect(res DuelResult, pMeters, rMeters float64) DuelResult {
	r.Gap = clamp(r.Gap-pMeters+rMeters, -MaxGap, MaxGap)
	res.Notes = append(res.Notes, fmt.Sprintf("Sin combate: tú +%.1f m, rival +%.1f m", pMeters, rMeters))
	switch net := pMeters - rMeters; {
	case net > 0:
		res.Winner, res.Meters = 1, net
	case net < 0:
		res.Winner, res.Meters = 2, -net
	}
	return res
}

// Movimientos básicos: se usan solos cuando no hay ninguna opción elegible.
var (
	NormalEntry = &Move{Name: "Normal Entry", Category: Defensive, Distance: 1, BasicMove: true,
		Description: "Entrada básica. Solo avanzas 1 m y no combates."}
	SteadyLine = &Move{Name: "Basic Line", Category: Defensive, Distance: 1, BasicMove: true,
		Description: "Mantienes la línea. Solo avanzas 1 m y no combates."}
	NormalExit = &Move{Name: "Normal Exit", Category: Defensive, Distance: 1, BasicMove: true,
		Description: "Salida básica. Solo avanzas 1 m y no combates."}
)

func fallback(p Phase) *Move {
	switch p {
	case Entry:
		return NormalEntry
	case Apex:
		return SteadyLine
	}
	return NormalExit
}
