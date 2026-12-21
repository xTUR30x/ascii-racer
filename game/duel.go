package game

import (
	"fmt"
	"math"
)

type DuelResult struct {
	Winner int     // 0 = empate, 1 = jugador, 2 = rival
	Meters float64 // metros aplicados
	Note   string  // efecto especial para el registro
}

// counterCut: metros que 'defender' (que ha perdido) le quita a 'attacker'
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

	// Los metros se calculan ANTES de pagar el coste
	pMeters := FinalMeters(pm, p, pc)
	rMeters := FinalMeters(rm, p, rc)

	r.Player.Spend(EffectiveCost(pm, pc.Rule))
	r.Rival.Spend(EffectiveCost(rm, rc.Rule))

	res := DuelResult{}
	switch {
	case beats(pm.Category, rm.Category):
		cut, label := counterCut(rm, rc, pm)
		res = DuelResult{Winner: 1, Meters: math.Max(pMeters-cut, 0)}
		if cut > 0 {
			res.Note = fmt.Sprintf("%s %.1f m", label, cut)
		}
		r.Gap -= res.Meters
	case beats(rm.Category, pm.Category):
		cut, label := counterCut(pm, pc, rm)
		res = DuelResult{Winner: 2, Meters: math.Max(rMeters-cut, 0)}
		if cut > 0 {
			res.Note = fmt.Sprintf("%s %.1f m", label, cut)
		}
		r.Gap += res.Meters
	}
	r.Gap = clamp(r.Gap, -MaxGap, MaxGap)
	return res
}
