package game

import (
	"fmt"
	"math"
)

func SectionHas(f SectionFeature) MovementCondition {
	return MovementCondition{
		Label: "Sección no apta",
		Check: func(c MovementContext) bool { return c.Section.Has(f) },
	}
}

func IsBehind() MovementCondition {
	return MovementCondition{
		Label: "Debes ir detrás",
		Check: func(c MovementContext) bool { return c.Gap > 0 },
	}
}

func IsLeading() MovementCondition {
	return MovementCondition{
		Label: "Debes ir líder",
		Check: func(c MovementContext) bool { return c.Gap < 0 },
	}
}

func IsClose() MovementCondition {
	return MovementCondition{
		Label: "Rival cerca (3 m)",
		Check: func(c MovementContext) bool { return math.Abs(c.Gap) <= CloseGap },
	}
}

// GapBetween: vas detrás, a una distancia entre lo y hi metros
func GapBetween(lo, hi float64) MovementCondition {
	return MovementCondition{
		Label: fmt.Sprintf("A %.0f-%.0f m detrás", lo, hi),
		Check: func(c MovementContext) bool { return c.Gap >= lo && c.Gap <= hi },
	}
}
