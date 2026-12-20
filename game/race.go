package game

import (
	"fmt"
	"math/rand"
	"time"
)

// draw dibuja la pantalla con las posiciones que salen del Gap actual
func (r *Race) draw(banner, status string, offset int, cards []MoveCard) {
	px, rx := r.CarXs()
	r.Render(Scene{Banner: banner, Status: status, PlayerX: px, RivalX: rx,
		Offset: offset, Next: r.NextSection(), Cards: cards})
}

// aiMove: la IA elige al azar entre sus movimientos disponibles
func (r *Race) aiMove(p Phase) *Move {
	ctx := r.ContextFor(false)
	all := r.Rival.Car.Moveset[ctx.Section.Name][p]

	var ok []*Move
	for _, m := range all {
		if BlockReason(m, ctx) == "" {
			ok = append(ok, m)
		}
	}
	if len(ok) == 0 {
		return all[0] // no debería pasar si hay un movimiento de coste 0
	}
	return ok[rand.Intn(len(ok))]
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

	idx := ChooseCard(cards, func(v []MoveCard) {
		r.draw("Elige tu movimiento", status, 0, v)
	})
	pm := cards[idx].Move
	rm := r.aiMove(p)

	// El rival revela su movimiento, con el color de su categoría
	r.draw("Rival: "+moveTag(rm), status, 0, nil)
	time.Sleep(1200 * time.Millisecond)

	old := r.Gap
	res := r.ResolveDuel(p, pm, rm)
	target := r.Gap
	r.Gap = old
	r.animateGap(old, target, status)

	// Registro del combate
	r.AddLog(fmt.Sprintf("[%s] Tú: %s  vs  %s: %s",
		status, moveTag(pm), r.Rival.Car.Name, moveTag(rm)))

	var banner string
	switch res.Winner {
	case 1:
		banner = Green + fmt.Sprintf("¡Ganas %.1f m!", res.Meters) + Reset
		r.AddLog(Green + fmt.Sprintf("  Ganas %.1f m. Gap: %+.1f m", res.Meters, r.Gap) + Reset)
	case 2:
		banner = Red + fmt.Sprintf("Pierdes %.1f m", res.Meters) + Reset
		r.AddLog(Red + fmt.Sprintf("  Pierdes %.1f m. Gap: %+.1f m", res.Meters, r.Gap) + Reset)
	default:
		banner = Yellow + "Empate: nadie gana metros" + Reset
		r.AddLog(Yellow + "  Empate: misma categoría, nadie gana metros" + Reset)
	}
	r.draw(banner, status, 0, nil)
	time.Sleep(1800 * time.Millisecond)
}

// runStraight: de momento una recta es solo una animación
func (r *Race) runStraight(sec *Section) {
	for f := 0; f < 25; f++ {
		r.draw("Recta: "+sec.Name, "Recta", f*3, nil)
		time.Sleep(50 * time.Millisecond)
	}
}

// RunSection juega la sección actual
func (r *Race) RunSection() {
	sec := r.Track[r.Current]
	if sec.Dir == DirStraight {
		r.runStraight(sec)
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
	r.AddLog("Carrera terminada. Gap final: " + fmt.Sprintf("%+.1f m", r.Gap))
	r.draw(msg, "Meta", 0, nil)
}

// RunRace: toda la carrera
func (r *Race) RunRace() {
	r.RunStart()
	for r.Current < len(r.Track)-1 {
		r.RunPositioning() // antes de cada curva (si la siguiente es recta no hace nada)
		r.Current++
		r.RunSection()
	}
	r.Finish()
}
