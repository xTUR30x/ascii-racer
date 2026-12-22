package data

import "ascii-racer/game"

// =============== ENTRY ===============

var LateBraking = &game.Move{
	Name: "Late Braking", Category: game.Offensive, Type: game.Brute, Distance: 4,
	Description: "Frenas lo más tarde posible para ganar metros.",
	Cost:        game.Resources{Brakes: 20},
}

var SecureBraking = &game.Move{
	Name: "Secure Braking", Category: game.Defensive, Type: game.Smooth, Distance: 1,
	Description: "Frenada segura que deja enfriar los frenos.",
	Cost:        game.Resources{Brakes: -5},
}

var TrailBraking = &game.Move{
	Name: "Trail Braking", Category: game.Technical, Type: game.Smooth, Distance: 2,
	Description: "Sueltas el freno progresivamente al girar.",
	Cost:        game.Resources{Brakes: 10},
}

var DiveBomb = &game.Move{
	Name: "Dive Bomb", Category: game.Offensive, Type: game.Brute, Distance: 6,
	Description: "Te lanzas al interior en el último instante. Solo detrás y a 3 m o menos.",
	Cost:        game.Resources{Brakes: 40},
	Requires:    []game.MovementCondition{game.IsBehind(), game.IsClose()},
}

var CloseDoor = &game.Move{
	Name: "Close Door", Category: game.Defensive, Type: game.Sly, Distance: 1.5,
	Description: "Cierras la trazada. Si el rival cerca usa Dive Bomb, le quitas 1 m.",
	Cost:        game.Resources{Brakes: 5},
	Requires:    []game.MovementCondition{game.IsLeading()},
	Counters:    []game.Counter{game.CutAgainst("Close Door resta", DiveBomb, 1)},
}

var DriftEntry = &game.Move{
	Name: "Drift Entry", Category: game.Technical, Type: game.Savage, Distance: 2,
	Description: "Colocas el coche de lado. Tu próximo Technical en Curva avanza +1.5 m.",
	Cost:        game.Resources{Brakes: 15},
	OnUse: []game.MoveEffect{
		game.NextMove("próximo Technical en Curva +1.5 m", game.Apex,
			game.OfCategory(game.Technical), 1.5, game.Resources{}),
	},
}

var LeftFootBraking = &game.Move{
	Name: "Left-Foot Braking", Category: game.Technical, Type: game.Savage, Distance: 1,
	Description: "Frenas con el pie izquierdo. Solo FWD/AWD. Tu próximo movimiento en Curva gasta 10 neumáticos menos.",
	Cost:        game.Resources{Brakes: 10},
	Requires:    []game.MovementCondition{game.DriveIn(game.FWD, game.AWD)},
	OnUse: []game.MoveEffect{
		game.NextMove("próximo movimiento en Curva: -10 neumáticos", game.Apex, nil, 0, game.Resources{Tires: -10}),
	},
}

var LiftAndCoast = &game.Move{
	Name: "Lift & Coast", Category: game.Defensive, Type: game.Smooth, Distance: 0.5,
	Description: "Levantas pronto el pie y dejas que la inercia frene el coche.",
	Cost:        game.Resources{Brakes: -10},
}

var EngineBraking = &game.Move{
	Name: "Engine Braking", Category: game.Technical, Type: game.Sly, Distance: 0.1,
	Description: "Punta-tacón: el motor ayuda a frenar. Tu próximo Offensive en Curva gana +0.5 m.",
	Cost:        game.Resources{Tires: -5, Brakes: -10},
	OnUse: []game.MoveEffect{
		game.NextMove("próximo Offensive en Curva +0.5 m", game.Apex,
			game.OfCategory(game.Offensive), 0.5, game.Resources{}),
	},
}

var MirrorBlock = &game.Move{
	Name: "Mirror Block", Category: game.Defensive, Type: game.Sly, Distance: 2,
	Description: "Te mueves al carril del rival. Anula el bono de persecución de sus ataques. Solo líder.",
	Cost:        game.Resources{Tires: 10, Brakes: 10},
	Requires:    []game.MovementCondition{game.IsLeading()},
	Counters:    []game.Counter{game.CancelChaseBonus("Mirror Block anula bono")},
	OnUse:       []game.MoveEffect{game.MoveToRivalLane()},
}

// =============== APEX ===============

// Condiciones sobre el movimiento del rival (se evalúan al resolver el duelo)
var (
	rivalDirty = game.RivalMoveIs("Rival Dirty",
		func(m *game.Move) bool { return m.Type == game.Dirty })
	rivalAttacks = game.RivalMoveIs("Rival ofensivo",
		func(m *game.Move) bool { return m.Category == game.Offensive || m.Type == game.Dirty })
	rivalDefends = game.RivalMoveIs("Rival defensivo",
		func(m *game.Move) bool { return m.Category == game.Defensive })
)

var BrakeCheck = &game.Move{
	Name: "Brake Check", Category: game.Offensive, Type: game.Brute, Distance: 3,
	Description: "Frenazo brusco al que viene detrás. Solo si vas líder: rival -1 m y +10 frenos en su próximo movimiento.",
	Cost:        game.Resources{Tires: 10, Brakes: 25},
	OnlyWhen:    []game.MovementCondition{game.IsLeading()},
	Hit:         1,
	OnUse: []game.MoveEffect{
		game.Hinder("rival: +10 frenos en su próximo movimiento", game.Apex, nil, 0,
			game.Resources{Brakes: 10}),
	},
}

var InertialDrift = &game.Move{
	Name: "Inertial Drift", Category: game.Defensive, Type: game.Savage, Distance: 3,
	Description: "Derrapas con inercia manteniendo la línea. Gasta pocos recursos.",
	Cost:        game.Resources{Tires: 5},
}

var GutterRun = &game.Move{
	Name: "Gutter Run", Category: game.Offensive, Type: game.Brute, Distance: 5.5,
	Description: "Atacas por la cuneta. Solo con gutter, yendo detrás y con el interior.",
	Cost:        game.Resources{Tires: 30},
	Requires: []game.MovementCondition{
		game.SectionHas(game.Gutter), game.IsBehind(), game.HasSide(game.Inside)},
}

var WallRide = &game.Move{
	Name: "Wall Ride", Category: game.Offensive, Type: game.Brute, Distance: 4,
	Description: "Usas la pared o el guardarraíl como apoyo. Solo con guardarraíl.",
	Cost:        game.Resources{Tires: 20},
	Requires:    []game.MovementCondition{game.SectionHas(game.Guardrail)},
}

var HandbrakeDrift = &game.Move{
	Name: "Handbrake Drift", Category: game.Technical, Type: game.Savage, Distance: 3,
	Description: "Freno de mano para girar. x1.5 en horquillas.",
	Cost:        game.Resources{Tires: 20},
	Modifiers:   []game.MovementModifier{game.ScaleIf("x1.5 en horquilla", 1.5, game.SectionHas(game.Hairpin))},
}

var BumpTap = &game.Move{
	Name: "BumpTap", Category: game.Offensive, Type: game.Dirty, Distance: 2,
	Description: "Golpe lateral: el rival pierde 1 m y no podrá repetir su movimiento en 3 Curvas. Detrás y cerca.",
	Cost:        game.Resources{Tires: 35, Brakes: 25},
	Requires:    []game.MovementCondition{game.IsBehind(), game.IsClose()},
	Unblockable: true,
	Hit:         1,
	OnUse:       []game.MoveEffect{game.LockRivalMove("bloquea su movimiento 3 Curvas", game.Apex, 3)},
}

var Switchback = &game.Move{
	Name: "Switchback", Category: game.Technical, Type: game.Smooth, Distance: 2,
	Description: "Si el rival ataca (Ofensivo o Dirty) lo anulas, avanzas 2 m e intercambiáis carril. Si no, 0 m.",
	Cost:        game.Resources{Tires: 15, Brakes: 20},
	OnlyWhen:    []game.MovementCondition{rivalAttacks},
	Nullifies:   []game.MovementCondition{rivalAttacks},
	OnUse:       []game.MoveEffect{game.SwapLanes()},
}

var ChassisBrace = &game.Move{
	Name: "ChassisBrace", Category: game.Defensive, Type: game.Brute, Distance: 1.5,
	Description: "Absorbes un golpe Dirty: inmune a sus efectos. Avanza 1.5 m solo contra un Dirty.",
	Cost:        game.Resources{Tires: 10, Brakes: 15},
	OnlyWhen:    []game.MovementCondition{rivalDirty},
	Immune:      []game.MoveType{game.Dirty},
}

var BlindAttack = &game.Move{
	Name: "Blind Attack", Category: game.Offensive, Type: game.Smooth, Distance: 5,
	Description: "Atacas desde el ángulo muerto. Vence a Técnicos, ignora defensas (x0.5 contra ellas). Detrás y cerca.",
	Cost:        game.Resources{Tires: 35},
	Requires:    []game.MovementCondition{game.IsBehind(), game.IsClose()},
	Pierces:     []game.BattleCategory{game.Defensive, game.Technical},
	Modifiers:   []game.MovementModifier{game.ScaleIf("contra defensivo", 0.5, rivalDefends)},
	OnUse: []game.MoveEffect{
		game.Conceal("el rival no te ve 3 turnos (mientras vayas detrás)", 3),
	},
}

var PowerOversteer = &game.Move{
	Name: "Power Oversteer", Category: game.Offensive, Type: game.Savage, Distance: 4,
	Description: "Solo RWD. Si encadenas un Offensive en Salida, ese avanza +1 m.",
	Cost:        game.Resources{Tires: 20},
	Requires:    []game.MovementCondition{game.DriveIn(game.RWD)},
	OnUse: []game.MoveEffect{
		game.NextMove("próximo Offensive en Salida +1 m", game.Exit,
			game.OfCategory(game.Offensive), 1, game.Resources{}),
	},
}

var LiftOffOversteer = &game.Move{
	Name: "Lift-Off Oversteer", Category: game.Technical, Type: game.Smooth, Distance: 3.5,
	Description: "Solo FWD. En horquillas, +1 m.",
	Cost:        game.Resources{Tires: 10},
	Requires:    []game.MovementCondition{game.DriveIn(game.FWD)},
	Modifiers:   []game.MovementModifier{game.BonusIf("horquilla", 1, game.SectionHas(game.Hairpin))},
}

var FourWheelDrift = &game.Move{
	Name: "Four-Wheel Drift", Category: game.Defensive, Type: game.Savage, Distance: 2.5,
	Description: "Solo AWD. Inmune a los efectos de los movimientos Dirty.",
	Cost:        game.Resources{Tires: 15},
	Requires:    []game.MovementCondition{game.DriveIn(game.AWD)},
	Immune:      []game.MoveType{game.Dirty},
}

var SteadyLine = &game.Move{
	Name: "Steady Line", Category: game.Defensive, Type: game.Smooth, Distance: 1.5,
	Description: "Trazada limpia y segura para ahorrar recursos.",
	Cost:        game.Resources{Tires: 5},
}

var InsideAttack = &game.Move{
	Name: "Inside Attack", Category: game.Offensive, Type: game.Brute, Distance: 3.5,
	ChaseBonus: 1, ChaseWhen: []game.MovementCondition{game.IsBehind(), game.RivalNotOn(game.Inside)},
	Description: "Te cuelas por dentro y tomas el interior. Detrás y con el interior libre: +1 m.",
	Cost:        game.Resources{Tires: 15},
	OnUse:       []game.MoveEffect{game.MoveToSide(game.Inside)},
}

var OutsideAttack = &game.Move{
	Name: "Outside Attack", Category: game.Offensive, Type: game.Brute, Distance: 2.5,
	ChaseBonus: 1, ChaseWhen: []game.MovementCondition{game.IsBehind(), game.RivalNotOn(game.Outside)},
	Description: "Te cuelas por fuera y tomas el exterior. Detrás y con el exterior libre: +1 m.",
	Cost:        game.Resources{Tires: 15},
	OnUse:       []game.MoveEffect{game.MoveToSide(game.Outside)},
}

// =============== EXIT ===============

var CleanExit = &game.Move{
	Name: "Clean Exit", Category: game.Defensive, Type: game.Smooth, Distance: 1,
	Description: "Salida limpia que cuida los neumáticos.",
	Cost:        game.Resources{Tires: -5},
}

var LaneSwitch = &game.Move{
	Name: "Lane Switch", Category: game.Technical, Type: game.Smooth, Distance: 2,
	Description: "Cambias de carril al salir. Solo si el otro carril está libre.",
	Cost:        game.Resources{Tires: 10},
	Requires:    []game.MovementCondition{game.OtherLaneFree()},
	OnUse:       []game.MoveEffect{game.FlipLane()},
}

var StrongExit = &game.Move{
	Name: "Strong Exit", Category: game.Offensive, Type: game.Brute, Distance: 3,
	Description: "Aceleras a fondo desde el vértice.",
	Cost:        game.Resources{Tires: 25},
}

var ProgressiveAccel = &game.Move{
	Name: "Progressive Accel", Category: game.Technical, Type: game.Smooth, Distance: 1,
	Description: "Aceleras con suavidad y recuperas frenos.",
	Cost:        game.Resources{Brakes: -5},
}

var Slipstream = &game.Move{
	Name: "Slipstream", Category: game.Offensive, Type: game.Smooth, Distance: 1.5,
	Description: "Te metes en la estela del rival. Solo detrás, a 3-5 m.",
	Cost:        game.Resources{Tires: 5},
	Requires:    []game.MovementCondition{game.IsBehind(), game.GapBetween(3, 5)},
}

var ShortShift = &game.Move{
	Name: "Short Shift", Category: game.Technical, Type: game.Savage, Distance: 0.5,
	Description: "Cambias pronto de marcha y estabilizas el coche. Tu próxima Entrada cuesta 10 frenos menos.",
	Cost:        game.Resources{Tires: -5},
	OnUse: []game.MoveEffect{
		game.NextMove("próxima Entrada: -10 frenos", game.Entry, nil, 0, game.Resources{Brakes: -10}),
	},
}

var TorquePull = &game.Move{
	Name: "Torque Pull", Category: game.Technical, Type: game.Savage, Distance: 1.5,
	Description: "Solo FWD. Si en Curva usaste un Defensive o Technical, +1 m.",
	Cost:        game.Resources{Tires: 10},
	Requires:    []game.MovementCondition{game.DriveIn(game.FWD)},
	Modifiers: []game.MovementModifier{
		game.BonusIf("combo con la Curva", 1, game.UsedLast(game.Apex, func(m *game.Move) bool {
			return m.Category == game.Defensive || m.Category == game.Technical
		}))},
}

var CatapultLaunch = &game.Move{
	Name: "Catapult Launch", Category: game.Offensive, Type: game.Savage, Distance: 1.5,
	Description: "Solo AWD. Tras una horquilla, cuesta solo 5 neumáticos.",
	Cost:        game.Resources{Tires: 10},
	Requires:    []game.MovementCondition{game.DriveIn(game.AWD)},
	CostIf: []game.CostRule{{
		Label: "horquilla: -5 neumáticos",
		When:  []game.MovementCondition{game.SectionHas(game.Hairpin)},
		Delta: game.Resources{Tires: -5},
	}},
}

var BreakTheTow = &game.Move{
	Name: "Break the Tow", Category: game.Defensive, Type: game.Sly, Distance: 1.5,
	Description: "Le quitas el aire limpio al rival: anula su Slipstream. Solo líder.",
	Cost:        game.Resources{Tires: 5},
	Requires:    []game.MovementCondition{game.IsLeading()},
	Nullifies: []game.MovementCondition{
		game.RivalMoveIs("Rival usa Slipstream", func(m *game.Move) bool { return m == Slipstream })},
}
