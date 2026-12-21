package data

import "ascii-racer/game"

// NewMoveset construye un set. [4] es un array de tamaño fijo:
// si pones 3 o 5 movimientos, no compila.
func NewMoveset(entry, apex, exit [4]*game.Move) game.PhaseMoves {
	return game.PhaseMoves{
		game.Entry: entry[:],
		game.Apex:  apex[:],
		game.Exit:  exit[:],
	}
}

// ---------- Sets predefinidos ----------

// Equilibrado: opciones siempre disponibles, solo Close Door y Rebufo son condicionales
var BalancedSet = NewMoveset(
	[4]*game.Move{LateBraking, SecureBraking, TrailBraking, CloseDoor},
	[4]*game.Move{InsideAttack, InertialDrift, OutsideAttack, HandbrakeDrift},
	[4]*game.Move{StrongExit, NormalExit, ProgressiveAccel, Slipstream},
)

// Agresivo: Dive Bomb, Gutter Run y Rebufo para el que va detrás
var AggressiveSet = NewMoveset(
	[4]*game.Move{LateBraking, DiveBomb, SecureBraking, TrailBraking},
	[4]*game.Move{InsideAttack, GutterRun, InertialDrift, OutsideAttack},
	[4]*game.Move{StrongExit, Slipstream, NormalExit, ProgressiveAccel},
)

// Defensivo: Close Door y movimientos que cuidan los recursos
var DefensiveSet = NewMoveset(
	[4]*game.Move{SecureBraking, CloseDoor, TrailBraking, LateBraking},
	[4]*game.Move{InertialDrift, InsideAttack, OutsideAttack, WallRide},
	[4]*game.Move{NormalExit, StrongExit, ProgressiveAccel, LaneChange},
)

// Técnico: Wall Ride y Handbrake Drift, que dependen de la sección
var TechnicalSet = NewMoveset(
	[4]*game.Move{TrailBraking, SecureBraking, LateBraking, CloseDoor},
	[4]*game.Move{WallRide, HandbrakeDrift, InsideAttack, InertialDrift},
	[4]*game.Move{ProgressiveAccel, LaneChange, StrongExit, NormalExit},
)
