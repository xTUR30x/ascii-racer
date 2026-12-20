package game

// MoveCard: una opción tal como se muestra en las cards.
// Si Move es nil, es una card genérica (Title + Lines), como las de carril.
type MoveCard struct {
	Move     *Move
	Locked   bool
	Reason   string // por qué está bloqueado
	Selected bool   // resaltada en amarillo (solo la usa la UI)
	Title    string // solo para cards genéricas
	Lines    []string
}

// BlockReason devuelve "" si el movimiento se puede usar, o el motivo si no
func BlockReason(m *Move, c MovementContext) string {
	if !c.Me.Resources.Covers(m.Cost) {
		return "Sin recursos"
	}
	for _, cond := range m.Requires {
		if !cond.Check(c) {
			return cond.Label
		}
	}
	return ""
}

// CardsFor construye las tarjetas del jugador para una fase de la sección actual
func (r *Race) CardsFor(p Phase) []MoveCard {
	ctx := r.ContextFor(true)
	moves := r.Player.Car.Moveset[ctx.Section.Name][p]

	cards := make([]MoveCard, 0, len(moves))
	for _, m := range moves {
		card := MoveCard{Move: m}
		if reason := BlockReason(m, ctx); reason != "" {
			card.Locked, card.Reason = true, reason
		}
		cards = append(cards, card)
	}
	return cards
}

// ChooseCard deja navegar con las flechas y elegir con Enter.
// Devuelve el índice elegido. show dibuja la pantalla con las cards recibidas.
func ChooseCard(cards []MoveCard, show func(view []MoveCard)) int {
	n := len(cards)
	sel := 0
	for sel < n-1 && cards[sel].Locked { // empieza en la primera disponible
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
