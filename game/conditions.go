package game

import "math"

func SectionHas(f SectionFeature) MovementCondition {
	return MovementCondition{
		Label: "La sección no tiene la característica necesaria",
		Check: func(c MovementContext) bool {
			for _, x := range c.Section.Features {
				if x == f {
					return true
				}
			}
			return false
		},
	}
}

func IsBehind() MovementCondition {
	return MovementCondition{
		Label: "Debes ir detrás del rival",
		Check: func(c MovementContext) bool { return c.Gap > 0 },
	}
}

func IsClose() MovementCondition {
	return MovementCondition{
		Label: "Rival a 3 m o menos",
		Check: func(c MovementContext) bool { return math.Abs(c.Gap) <= CloseGap },
	}
}
