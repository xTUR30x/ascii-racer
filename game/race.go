package game

import (
	"fmt"
	"time"
)

// draw dibuja la pantalla con las posiciones que salen del Gap actual
func (r *Race) draw(banner, status string, offset int, cards []MoveCard) {
	px, rx := r.CarXs()
	r.Render(Scene{Banner: banner, Status: status, PlayerX: px, RivalX: rx,
		Offset: offset, Next: r.NextSection(), Cards: cards})
}

// settle: cierra la fase. Descarta buffs gastados y aplica los efectos de los movimientos usados.
func (r *Race) settle(p Phase, res DuelResult, pm, rm *Move) {
	for s, m := range map[*CarState]*Move{r.Player: pm, r.Rival: rm} {
		if s.Last == nil {
			s.Last = map[Phase]*Move{}
		}
		s.Last[p] = m
	}
	for _, s := range []*CarState{r.Player, r.Rival} {
		s.dropBuffs(p)
		s.tickLocks(p)
		if s.Concealed > 0 {
			s.Concealed--
		}
	}
	r.useEffects("Tú", pm, res.PCtx, res.PAnnulled)
	r.useEffects("Rival", rm, res.RCtx, res.RAnnulled)
}

// useEffects aplica los OnUse, salvo que el movimiento haya sido anulado o no cumpla OnlyWhen
func (r *Race) useEffects(who string, m *Move, c MovementContext, annulled bool) {
	if annulled || !allMet(m.OnlyWhen, c) {
		return
	}
	for _, e := range m.OnUse {
		e.Apply(c)
		r.AddLog(Gray + "  " + who + ": " + e.Label + Reset)
	}
}

// aiMove: la IA elige entre sus movimientos disponibles según su perfil
func (r *Race) aiMove(p Phase) *Move {
	ctx := r.ContextFor(false)
	all := r.Rival.Car.Moveset[p]
	if len(all) > MaxCards {
		all = all[:MaxCards]
	}

	var ok []*Move
	for _, m := range all {
		if BlockReason(m, p, ctx) == "" {
			ok = append(ok, m)
		}
	}
	if len(ok) == 0 {
		return fallback(p)
	}
	profile := r.ai()
	if r.rivalBlinded() {
		profile = AIRandom
	}
	return profile.Pick(ok)
}

// animateGap mueve los coches suavemente de un gap a otro
func (r *Race) animateGap(from, to float64, status string) {
	const frames = 12
	for f := 1; f <= frames; f++ {
		r.Gap = from + (to-from)*float64(f)/frames
		r.draw("¡Duelo!", status, f*3, nil)
		time.Sleep(50 * time.Millisecond)
	}
	r.Gap = to
}

// RunPhase: una fase (Entry, Apex o Exit) de la sección actual
func (r *Race) RunPhase(p Phase) {
	status := PhaseName(p)
	cards := r.CardsFor(p)

	var pm *Move
	if HasAvailable(cards) {
		idx := ChooseCard(cards, func(v []MoveCard) {
			r.draw("Elige tu movimiento", status, 0, v)
		})
		pm = cards[idx].Move
	} else {
		pm = fallback(p)
		r.draw(Red+"Sin recursos: "+Reset+moveTag(pm), status, 0, cards)
		time.Sleep(1800 * time.Millisecond)
		r.AddLog(Red + "  Sin opciones: se usa el movimiento por defecto" + Reset)
	}
	rm := r.aiMove(p)

	r.draw("Rival: "+moveTag(rm), status, 0, nil)
	time.Sleep(1200 * time.Millisecond)

	old := r.Gap
	res := r.ResolveDuel(p, pm, rm)
	target := r.Gap
	r.Gap = old
	r.animateGap(old, target, status)

	r.AddLog(fmt.Sprintf("[%s] Tú: %s  vs  %s: %s",
		status, moveTag(pm), r.Rival.Car.Name, moveTag(rm)))

	var banner string
	switch res.Winner {
	case 1:
		banner = Green + fmt.Sprintf("¡Ganas %.1f m!", res.Meters) + Reset
		r.AddLog(Green + fmt.Sprintf("  Ganas %.1f m. Gap: %s", res.Meters, r.gapText()) + Reset)
	case 2:
		banner = Red + fmt.Sprintf("Pierdes %.1f m", res.Meters) + Reset
		r.AddLog(Red + fmt.Sprintf("  Pierdes %.1f m. Gap: %s", res.Meters, r.gapText()) + Reset)
	default:
		banner = Yellow + "Empate: nadie gana metros" + Reset
		r.AddLog(Yellow + "  Empate: misma categoría, nadie gana metros" + Reset)
	}
	for _, n := range res.Notes {
		r.AddLog(Yellow + "  " + n + Reset)
	}
	r.settle(p, res, pm, rm) // antes: r.settle(p, pm, rm)
	r.TickWeather()
	r.draw(banner, status, 0, nil)
	time.Sleep(1800 * time.Millisecond)
}

// runStraight: de momento una recta es solo una animación
func (r *Race) runStraight(sec *Section) {
	gain := StraightGain(r.Player.Car, r.Rival.Car, sec.Length)
	from := r.Gap
	to := clamp(from-gain, -MaxGap, MaxGap) // ganar metros reduce el gap

	const frames = 25
	for f := 1; f <= frames; f++ {
		r.Gap = from + (to-from)*float64(f)/frames
		r.draw("Recta: "+sec.Name, "Recta", f*3, nil) // nil = sin cards
		time.Sleep(50 * time.Millisecond)
	}
	r.Gap = to

	banner := Yellow + "Recta: igualdad" + Reset
	switch {
	case gain > 0.05:
		banner = Green + fmt.Sprintf("Recta: ganas %.1f m", gain) + Reset
	case gain < -0.05:
		banner = Red + fmt.Sprintf("Recta: pierdes %.1f m", -gain) + Reset
	}
	r.AddLog(fmt.Sprintf("Recta: %s %.0f vs %s %.0f km/h",
		r.Player.Car.Name, StraightSpeed(r.Player.Car),
		r.Rival.Car.Name, StraightSpeed(r.Rival.Car)))
	r.AddLog(banner)

	r.TickWeather() // una recta cuenta como un turno de clima
	r.draw(banner, "Recta", 0, nil)
	time.Sleep(1500 * time.Millisecond)
}

// RunSection juega la sección actual
func (r *Race) RunSection() {
	sec := r.Track[r.Current]
	if sec.Dir == DirStraight {
		r.runStraight(sec) // rectas: sin cards, sin duelo
		return
	}
	for _, p := range []Phase{Entry, Apex, Exit} {
		r.RunPhase(p)
	}
}

// Finish: pantalla de meta
func (r *Race) Finish() {
	msg := Yellow + "Empate fotográfico" + Reset
	if r.Gap < 0 {
		msg = Green + "¡VICTORIA!" + Reset
	} else if r.Gap > 0 {
		msg = Red + "Derrota..." + Reset
	}
	r.AddLog(fmt.Sprintf("Carrera terminada. Gap final: %+.1f m", r.Gap))
	r.draw(msg, "Meta", 0, nil)
}

// RunRace: toda la carrera
func (r *Race) RunRace() {
	r.StartWeather()
	r.RunStart()
	for r.Current < len(r.Track)-1 {
		r.RunPositioning()
		r.Current++
		r.RunSection()
	}
	r.Finish()
}
