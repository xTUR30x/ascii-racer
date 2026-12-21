package game

import "math"

// Has indica si la sección tiene un rasgo
func (s *Section) Has(f SectionFeature) bool {
	for _, x := range s.Features {
		if x == f {
			return true
		}
	}
	return false
}

// CutAgainst: si el rival usa 'target' estando cerca, le quita 'meters'
func CutAgainst(label string, target *Move, meters float64) Counter {
	return Counter{
		Label: label,
		Cut: func(c MovementContext, rival *Move) float64 {
			if rival == target && math.Abs(c.Gap) <= CloseGap {
				return meters
			}
			return 0
		},
	}
}

// BonusOnFeature multiplica los metros si la sección tiene ese rasgo
func BonusOnFeature(f SectionFeature, factor float64) MovementModifier {
	return MovementModifier{
		Label: "Bonus de sección",
		Apply: func(c MovementContext, m float64) float64 {
			if c.Section.Has(f) {
				return m * factor
			}
			return m
		},
	}
}

// WeatherBonus multiplica los metros si hay ese clima
func WeatherBonus(w Weather, factor float64) MovementModifier {
	return MovementModifier{
		Label: "Efecto del clima",
		Apply: func(c MovementContext, m float64) float64 {
			if c.Weather == w {
				return m * factor
			}
			return m
		},
	}
}
