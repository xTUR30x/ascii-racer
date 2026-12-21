package game

import "fmt"

// Validate comprueba la pista antes de jugar (llámala antes de abrir la pantalla del juego)
func (c *Circuit) Validate(cars ...*Car) error {
	if len(c.Sections) < 2 {
		return fmt.Errorf("pista %q: necesita al menos 2 secciones", c.Name)
	}
	if c.Sections[0].Dir != DirStraight {
		return fmt.Errorf("pista %q: la primera sección debe ser una recta (la salida)", c.Name)
	}
	total := 0.0
	for _, p := range c.WeatherOdds {
		total += p
	}
	if total <= 0 {
		return fmt.Errorf("pista %q: las probabilidades de clima suman 0", c.Name)
	}

	for _, car := range cars {
		for _, ph := range []Phase{Entry, Apex, Exit} {
			if n := len(car.Moveset[ph]); n != MaxCards {
				return fmt.Errorf("%s: la fase %s tiene %d movimientos y debe tener %d",
					car.Name, PhaseName(ph), n, MaxCards)
			}
		}
	}
	return nil
}

// NewRace monta una carrera sobre una pista
func NewRace(c *Circuit, rules WeatherTable, player, rival *Car, ai *AIProfile) *Race {
	return &Race{
		Track:        c.Sections,
		Circuit:      c,
		WeatherRules: rules,
		Player:       NewCarState(player, Left),
		Rival:        NewCarState(rival, Right),
		RivalAI:      ai,
	}
}
