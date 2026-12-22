package game

import (
	"fmt"
	"math"
	"time"
)

const InsideBonus = 1.0 // metros que da el carril interior

// InsideLane devuelve el carril interior de una curva (ok=false si es recta)
func InsideLane(s *Section) (Lane, bool) {
	switch s.Dir {
	case DirRight:
		return Right, true
	case DirLeft:
		return Left, true
	}
	return Left, false
}

// CarXs calcula las columnas de cada coche a partir del Gap
func (r *Race) CarXs() (px, rx int) {
	const leadX = 30
	if r.playerBlinded() {
		return leadX, leadX
	}
	trail := leadX - int(math.Abs(r.Gap)*ColsPerMeter)
	if trail < 0 {
		trail = 0
	}
	switch {
	case r.Gap > 0:
		return trail, leadX
	case r.Gap < 0:
		return leadX, trail
	}
	return leadX, leadX
}

// ApplyPositioning aplica las reglas de carril y devuelve un mensaje corto
func (r *Race) ApplyPositioning(sec *Section, pLane, rLane Lane) string {
	inside, ok := InsideLane(sec)
	if !ok {
		return "Sin curva: no hay posicionamiento"
	}
	if r.Gap == 0 {
		// PENDIENTE: puerta con puerta (mantener carril o retroceder)
		return "Lado a lado: mantienen carril"
	}

	r.Player.Lane, r.Rival.Lane = pLane, rLane

	playerFollows := r.Gap > 0
	fLane, lLane := rLane, pLane
	if playerFollows {
		fLane, lLane = pLane, rLane
	}

	f := math.Abs(r.Gap) // metros que el perseguidor va detrás
	msg := ""

	switch {
	case fLane == lLane:
		msg = "Mismo carril: sin cambios"
	case f <= CloseGap && fLane == inside:
		f = -InsideBonus
		msg = "Paralelo por dentro: adelanta 1 m"
	case f <= CloseGap:
		f += InsideBonus
		msg = "Paralelo por fuera: el líder gana 1 m"
	case fLane == inside:
		f -= InsideBonus
		msg = "Interior: recorta 1 m"
	default:
		msg = "Por fuera y lejos: sin cambios"
	}

	if playerFollows {
		r.Gap = f
	} else {
		r.Gap = -f
	}
	r.Gap = clamp(r.Gap, -MaxGap, MaxGap)
	return msg
}

// laneCards: las dos opciones de carril (índice = Lane). En curva ciega no se ve el interior.
func laneCards(inside Lane, blind bool) []MoveCard {
	mk := func(l Lane, title, arrow string) MoveCard {
		tag := "exterior"
		if l == inside {
			tag = "INTERIOR +1m"
		}
		if blind {
			tag = "???"
		}
		return MoveCard{Title: title, Lines: []string{arrow, tag}}
	}
	return []MoveCard{
		mk(Left, "Izquierda", "<---"),
		mk(Right, "Derecha", "--->"),
	}
}

// RunPositioning: fase de posicionamiento antes de la próxima curva
func (r *Race) RunPositioning() {
	sec := r.NextSection()
	if sec == nil {
		return
	}
	inside, ok := InsideLane(sec)
	if !ok {
		return
	}

	fog := r.HidesInfo()
	blind := sec.Has(Blind) || fog
	hint := "interior: " + laneText(inside)
	ai := r.ai()
	if blind {
		hint = "curva ciega"
		if fog {
			hint = "niebla"
		}
		ai = AIRandom
	}

	show := func(banner string, cards []MoveCard) {
		px, rx := r.CarXs()
		r.Render(Scene{Banner: banner, Status: PhaseName(Positioning),
			PlayerX: px, RivalX: rx, Next: sec, Cards: cards})
	}
	cards := laneCards(inside, blind)

	var pLane, rLane Lane
	if r.Gap <= 0 { // el jugador lidera (o gap 0): elige primero
		idx := ChooseCard(cards, func(v []MoveCard) {
			show("Elige carril ("+hint+")", v)
		})
		pLane = Lane(idx)
		rLane = ai.Lane(inside)
	} else { // el rival lidera: elige primero
		rLane = ai.Lane(inside)
		idx := ChooseCard(cards, func(v []MoveCard) {
			show("Rival: "+laneText(rLane)+". Elige ("+hint+")", v)
		})
		pLane = Lane(idx)
	}

	msg := r.ApplyPositioning(sec, pLane, rLane)
	r.AddLog(fmt.Sprintf("Carril: tú %s, %s %s", laneText(pLane), r.Rival.Car.Name, laneText(rLane)))
	r.AddLog("  " + msg)
	show(msg, nil)
	time.Sleep(2500 * time.Millisecond)
}
