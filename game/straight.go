package game

import "math"

const (
	RefWeight      = 1200.0 // kg de un coche "neutro"
	WeightExponent = 0.5    // cuánto importa el peso (0 = nada, 1 = mucho)
	StraightScale  = 0.25   // convierte la ventaja de velocidad en metros de gap
)

// StraightSpeed: velocidad efectiva en recta (km/h equivalentes)
func StraightSpeed(c *Car) float64 {
	if c.Speed <= 0 || c.Weight <= 0 {
		return 0
	}
	return c.Speed * math.Pow(RefWeight/c.Weight, WeightExponent)
}

// StraightGain: metros que gana el coche p sobre el r en una recta (negativo = pierde)
func StraightGain(p, r *Car, length float64) float64 {
	sp, sr := StraightSpeed(p), StraightSpeed(r)
	if sp+sr == 0 {
		return 0
	}
	diff := (sp - sr) / ((sp + sr) / 2)
	return diff * length * StraightScale
}
