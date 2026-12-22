package game

import "fmt"

const MaxCards = 4 // la UI dibuja 4 cards

// Improvise: movimiento de emergencia cuando todo lo demás está bloqueado
var Improvise = &Move{
	Name: "Improvisar", Category: Defensive, Distance: 1,
	Description: "Sin opciones: conduces como puedes.",
}

type MoveCard struct {
	Move     *Move
	Cost     Resources
	Locked   bool
	Reason   string
	Selected bool
	Title    string // solo para cards genéricas (carriles)
	Lines    []string
}

// BlockReason devuelve "" si el movimiento se puede usar, o el motivo si no
func BlockReason(m *Move, p Phase, c MovementContext) string {
	if left, ok := c.Me.lockOn(p, m); ok {
		return fmt.Sprintf("Bloqueado (%d)", left)
	}
	if !c.Me.Resources.Covers(CostFor(m, p, c)) {
		return "Sin recursos"
	}
	for _, cond := range m.Requires {
		if !cond.Check(c) {
			if c.Blinded {
				return "???" // sin visión no sabes por qué
			}
			return cond.Label
		}
	}
	return ""
}

// CardsFor: las cards del jugador (máximo 4) para una fase de la sección actual
func (r *Race) CardsFor(p Phase) []MoveCard {
	ctx := r.ContextFor(true)
	moves := r.Player.Car.Moveset[p]
	if len(moves) > MaxCards {
		moves = moves[:MaxCards]
	}

	cards := make([]MoveCard, 0, len(moves))
	for _, m := range moves {
		card := MoveCard{Move: m, Cost: CostFor(m, p, ctx)}
		if reason := BlockReason(m, p, ctx); reason != "" {
			card.Locked, card.Reason = true, reason
		}
		cards = append(cards, card)
	}
	return cards
}

// HasAvailable: ¿hay al menos una card que se pueda elegir?
func HasAvailable(cards []MoveCard) bool {
	for _, c := range cards {
		if !c.Locked {
			return true
		}
	}
	return false
}

// ChooseCard: flechas para navegar, Enter para elegir. Devuelve el índice.
// Llámala solo si HasAvailable(cards) es true, o no terminará nunca.
func ChooseCard(cards []MoveCard, show func(view []MoveCard)) int {
	n := len(cards)
	sel := 0
	for sel < n-1 && cards[sel].Locked {
		sel++
	}
	for {
		view := make([]MoveCard, n)
		copy(view, cards)
		view[sel].Selected = true
		show(view)

		switch ReadKey() {
		case KeyLeft, KeyUp:
			sel = (sel - 1 + n) % n
		case KeyRight, KeyDown:
			sel = (sel + 1) % n
		case KeyEnter:
			if !cards[sel].Locked {
				return sel
			}
		}
	}
}
