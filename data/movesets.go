package data

import "ascii-racer/game"

// standardMoveset: los 4 movimientos de cada fase, sección por sección.
// Cambia lo que quieras para probar combinaciones.
func standardMoveset() map[string]game.PhaseMoves {
	set := map[string]game.PhaseMoves{}

	add := func(section string, entry, apex, exit []*game.Move) {
		set[section] = game.PhaseMoves{game.Entry: entry, game.Apex: apex, game.Exit: exit}
	}

	// Exit común a todas las curvas
	exit := []*game.Move{StrongExit, NormalExit, ProgressiveAccel, Slipstream}

	add(SecFastCorner,
		[]*game.Move{LateBraking, NormalBraking, TrailBraking, DiveBomb},
		[]*game.Move{InsideAttack, InertialDrift, OutsideAttack, WallRide},
		exit)

	add(SecCobbles,
		[]*game.Move{LateBraking, NormalBraking, TrailBraking, CloseDoor},
		[]*game.Move{InsideAttack, InertialDrift, OutsideAttack, HandbrakeDrift},
		exit)

	add(SecLongBanked,
		[]*game.Move{LateBraking, NormalBraking, TrailBraking, DiveBomb},
		[]*game.Move{InsideAttack, InertialDrift, OutsideAttack, WallRide},
		exit)

	add(SecBlind,
		[]*game.Move{LateBraking, NormalBraking, TrailBraking, CloseDoor},
		[]*game.Move{InsideAttack, InertialDrift, OutsideAttack, HandbrakeDrift},
		exit)

	add(SecHairpin,
		[]*game.Move{LateBraking, NormalBraking, DiveBomb, CloseDoor},
		[]*game.Move{InsideAttack, GutterRun, InertialDrift, HandbrakeDrift},
		exit)

	return set
}
