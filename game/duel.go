package game

type DuelResult struct {
	Winner int     // 0 = draw, 1 = player, 2 = rival
	Meters float64 // distance covered by the winner
}

// Resolves a duel between the player and rival, returning the winner and the distance covered
func (r *Race) ResolveDuel(p Phase, pm, rm *Move) DuelResult {
	pc, rc := r.ContextFor(true), r.ContextFor(false)

	// Los metros se calculan ANTES de pagar el coste
	pMeters := FinalMeters(pm, p, pc)
	rMeters := FinalMeters(rm, p, rc)

	// Coste: se paga siempre (valor por defecto)
	r.Player.Spend(pm.Cost)
	r.Rival.Spend(rm.Cost)

	res := DuelResult{}
	switch {
	case beats(pm.Category, rm.Category):
		res = DuelResult{1, pMeters}
		r.Gap -= pMeters // el jugador gana terreno
	case beats(rm.Category, pm.Category):
		res = DuelResult{2, rMeters}
		r.Gap += rMeters
	}
	r.Gap = clamp(r.Gap, -MaxGap, MaxGap)
	return res
}
