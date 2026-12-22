package game

import (
	"fmt"
	"math/rand"
)

const MaxWeatherTurns = 5

var AllWeathers = []Weather{Sunny, Rainy, Windy, Foggy}

func WeatherName(w Weather) string {
	switch w {
	case Sunny:
		return "Soleado"
	case Rainy:
		return "Lluvioso"
	case Windy:
		return "Ventoso"
	case Foggy:
		return "Niebla"
	}
	return "?"
}

// WeatherTable: la regla de cada clima
type WeatherTable map[Weather]WeatherRule

func (w WeatherRule) tires() float64 {
	if w.TiresMult == 0 {
		return 1
	}
	return w.TiresMult
}

func (w WeatherRule) brakes() float64 {
	if w.BrakesMult == 0 {
		return 1
	}
	return w.BrakesMult
}

// MetersFor: factor total sobre los metros de un movimiento
func (w WeatherRule) MetersFor(m *Move) float64 {
	f := 1.0
	if k, ok := w.ByCategory[m.Category]; ok {
		f *= k
	}
	if k, ok := w.ByMove[m]; ok {
		f *= k
	}
	f *= factor(w.ByType, m.Type)
	return f
}

// EffectiveCost: el coste real con el clima. Solo se encarece lo que se gasta;
// lo que se recupera (negativo) no cambia.
func EffectiveCost(m *Move, rule WeatherRule) Resources {
	c := m.Cost
	if c.Tires > 0 {
		c.Tires *= rule.tires()
	}
	if c.Brakes > 0 {
		c.Brakes *= rule.brakes()
	}
	return c
}

// rule: la regla del clima actual (vacía si no hay tabla)
func (r *Race) rule() WeatherRule { return r.WeatherRules[r.Weather] }

// HidesInfo: ¿el clima actual oculta la próxima sección?
func (r *Race) HidesInfo() bool { return r.rule().HideWith != nil }

// RollWeather elige un clima según las probabilidades de la pista
// y una duración aleatoria de 1 a MaxWeatherTurns.
func (r *Race) RollWeather() {
	var odds map[Weather]float64
	if r.Circuit != nil {
		odds = r.Circuit.WeatherOdds
	}

	total := 0.0
	for _, w := range AllWeathers {
		total += odds[w]
	}

	r.Weather = Sunny
	if total > 0 {
		roll := rand.Float64() * total
		for _, w := range AllWeathers {
			if odds[w] <= 0 {
				continue
			}
			r.Weather = w // guarda el último válido por si sobra algún decimal
			roll -= odds[w]
			if roll < 0 {
				break
			}
		}
	}
	r.WeatherLeft = 1 + rand.Intn(MaxWeatherTurns)
}

func (r *Race) announceWeather(prefix string) {
	r.AddLog(fmt.Sprintf("%s%s%s: %s (%d turnos)",
		Yellow, prefix, Reset, WeatherName(r.Weather), r.WeatherLeft))
	if d := r.rule().Description; d != "" {
		r.AddLog(Gray + "  " + d + Reset)
	}
}

// StartWeather: clima inicial de la carrera
func (r *Race) StartWeather() {
	r.RollWeather()
	r.announceWeather("Clima inicial")
}

// TickWeather: pasa un turno. Si el clima se agota, se vuelve a tirar.
func (r *Race) TickWeather() {
	r.WeatherLeft--
	if r.WeatherLeft > 0 {
		return
	}
	old := r.Weather
	r.RollWeather()
	if r.Weather == old {
		r.announceWeather("El clima continúa")
	} else {
		r.announceWeather("Cambia el clima")
	}
}
