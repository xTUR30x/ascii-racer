package data

import "ascii-racer/game"

// ---------- ENTRY (gastan frenos) ----------
var LateBraking = &game.Move{
	Name: "Frenada Tardía", Category: game.Offensive, Distance: 4,
	Description: "Frenas lo más tarde posible para ganar metros.",
	Cost:        game.Resources{Brakes: 25},
}
var NormalBraking = &game.Move{
	Name: "Frenada Normal", Category: game.Defensive, Distance: 2.5,
	Description: "Frenada segura que además deja enfriar los frenos.",
	Cost:        game.Resources{Brakes: -5},
}
var TrailBraking = &game.Move{
	Name: "Trail Braking", Category: game.Technical, Distance: 3,
	Description: "Sueltas el freno progresivamente al girar.",
	Cost:        game.Resources{Brakes: 10},
}

// ---------- APEX (gastan neumáticos) ----------
var InertialDrift = &game.Move{
	Name: "Inertial Drift", Category: game.Defensive, Distance: 3,
	Description: "Derrapas con inercia manteniendo la línea. No gasta.",
	Cost:        game.Resources{},
}
var GutterRun = &game.Move{
	Name: "Gutter Run", Category: game.Offensive, Distance: 5.5,
	Description: "Atacas por la cuneta. Solo en secciones con gutter.",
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

// ---------- EXIT (gastan neumáticos) ----------
var NormalExit = &game.Move{
	Name: "Salida Normal", Category: game.Defensive, Distance: 2.5,
	Description: "Salida limpia que cuida los neumáticos.",
	Cost:        game.Resources{Tires: -5},
}
var LaneChange = &game.Move{
	Name: "Cambio de Carril", Category: game.Technical, Distance: 3,
	Description: "Cambias de carril al salir.",
	Cost:        game.Resources{Tires: 10},
	// pendiente: no poder entrar al carril del rival (irá con la lógica de carriles)
}
var StrongExit = &game.Move{
	Name: "Salida Fuerte", Category: game.Offensive, Distance: 5,
	Description: "Aceleras a fondo desde el vértice.",
	Cost:        game.Resources{Tires: 25},
}
