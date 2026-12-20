package game

// Returns CarState for a given car and lane
func NewCarState(car *Car, lane Lane) *CarState {
	return &CarState{
		Car:       car,
		Lane:      lane,
		Resources: car.MaxResources,
	}
}

// Returns true if the resources cover the cost
func (r Resources) Covers(cost Resources) bool {
	return r.Tires >= cost.Tires && r.Brakes >= cost.Brakes
}

// Spend resources, clamping to 0 and max
func (s *CarState) Spend(cost Resources) {
	s.Resources.Tires = clamp(s.Resources.Tires-cost.Tires, 0, s.Car.MaxResources.Tires)
	s.Resources.Brakes = clamp(s.Resources.Brakes-cost.Brakes, 0, s.Car.MaxResources.Brakes)
}

// Gain resources, clamping to 0 and max
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
