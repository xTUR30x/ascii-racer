package data

import "ascii-racer/game"

// =============== ENTRY (gastan frenos) ===============

var LateBraking = &game.Move{
	Name: "Frenada Tardía", Category: game.Offensive, Distance: 4,
	Description: "Frenas lo más tarde posible para ganar metros.",
	Cost:        game.Resources{Brakes: 25},
}

var NormalBraking = &game.Move{
	Name: "Frenada Normal", Category: game.Defensive, Distance: 2.5,
	Description: "Frenada segura que deja enfriar los frenos.",
	Cost:        game.Resources{Brakes: -5},
}

var TrailBraking = &game.Move{
	Name: "Trail Braking", Category: game.Technical, Distance: 3,
	Description: "Sueltas el freno progresivamente al girar.",
	Cost:        game.Resources{Brakes: 10},
}

var DiveBomb = &game.Move{
	Name: "Dive Bomb", Category: game.Offensive, Distance: 6,
	Description: "Te lanzas al interior en el último instante. Solo detrás y a 3 m o menos.",
	Cost:        game.Resources{Brakes: 40},
	Requires:    []game.MovementCondition{game.IsBehind(), game.IsClose()},
}

var CloseDoor = &game.Move{
	Name: "Close Door", Category: game.Defensive, Distance: 3,
	Description: "Cierras la trazada. Si el rival cerca usa Dive Bomb, le quitas 1 m.",
	Cost:        game.Resources{Brakes: 5},
	Requires:    []game.MovementCondition{game.IsLeading()},
	Counters:    []game.Counter{game.CutAgainst("Close Door resta", DiveBomb, 1)},
}

// =============== APEX (gastan neumáticos) ===============

var InertialDrift = &game.Move{
	Name: "Inertial Drift", Category: game.Defensive, Distance: 3,
	Description: "Derrapas con inercia manteniendo la línea. No gasta.",
	Cost:        game.Resources{},
}

var GutterRun = &game.Move{
	Name: "Gutter Run", Category: game.Offensive, Distance: 5.5,
	Description: "Atacas por la cuneta. Solo con gutter y yendo detrás.",
	Cost:        game.Resources{Tires: 30},
	Requires:    []game.MovementCondition{game.SectionHas(game.Gutter), game.IsBehind()},
}

var InsideAttack = &game.Move{
	Name: "Ataque Interior", Category: game.Offensive, Distance: 4.5,
	Description: "Te cuelas por dentro de la curva.",
	Cost:        game.Resources{Tires: 25},
}

var OutsideAttack = &game.Move{
	Name: "Ataque Exterior", Category: game.Technical, Distance: 3.5,
	Description: "Barrido por fuera para ganar velocidad de salida.",
	Cost:        game.Resources{Tires: 15},
}

var WallRide = &game.Move{
	Name: "Wall Ride", Category: game.Technical, Distance: 5,
	Description: "Usas el peralte como trampolín. Solo con banking.",
	Cost:        game.Resources{Tires: 20},
	Requires:    []game.MovementCondition{game.SectionHas(game.Banking)},
}

var HandbrakeDrift = &game.Move{
	Name: "Handbrake Drift", Category: game.Technical, Distance: 3,
	Description: "Freno de mano para girar. x1.5 en horquillas.",
	Cost:        game.Resources{Tires: 20},
	Modifiers:   []game.MovementModifier{game.BonusOnFeature(game.Hairpin, 1.5)},
}

// =============== EXIT (gastan neumáticos) ===============

var NormalExit = &game.Move{
	Name: "Salida Normal", Category: game.Defensive, Distance: 2.5,
	Description: "Salida limpia que cuida los neumáticos.",
	Cost:        game.Resources{Tires: -5},
}

var LaneChange = &game.Move{
	Name: "Cambio de Carril", Category: game.Technical, Distance: 3,
	Description: "Cambias de carril al salir. (aún no cambia el carril)",
	Cost:        game.Resources{Tires: 10},
}

var StrongExit = &game.Move{
	Name: "Salida Fuerte", Category: game.Offensive, Distance: 5,
	Description: "Aceleras a fondo desde el vértice.",
	Cost:        game.Resources{Tires: 25},
}

var ProgressiveAccel = &game.Move{
	Name: "Acel. Progresiva", Category: game.Technical, Distance: 2,
	Description: "Aceleras con suavidad y recuperas neumáticos.",
	Cost:        game.Resources{Tires: -8},
}

var Slipstream = &game.Move{
	Name: "Rebufo", Category: game.Offensive, Distance: 2.5,
	Description: "Te metes en la estela del rival. Solo detrás, a 3-5 m.",
	Cost:        game.Resources{Tires: 5},
	Requires:    []game.MovementCondition{game.IsBehind(), game.GapBetween(3, 5)},
}
