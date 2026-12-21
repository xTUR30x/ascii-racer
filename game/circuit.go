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

	for _, s := range c.Sections {
		if s.Dir == DirStraight {
			continue
		}
		for _, car := range cars {
			pm, ok := car.Moveset[s.Name]
			if !ok {
				return fmt.Errorf("pista %q: %s no tiene movimientos para %q", c.Name, car.Name, s.Name)
			}
			for _, ph := range []Phase{Entry, Apex, Exit} {
				if len(pm[ph]) == 0 {
					return fmt.Errorf("pista %q: %s no tiene movimientos de %s en %q",
						c.Name, car.Name, PhaseName(ph), s.Name)
				}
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
