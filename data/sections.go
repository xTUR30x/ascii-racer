package data

import "ascii-racer/game"

const (
	SecStart      = "Recta de Salida"
	SecFastCorner = "Curva Rápida"
	SecStraight   = "Recta Principal"
	SecHairpin    = "Horquilla"
)

// affinity rellena siempre las tres categorías (evita el bug del 0)
func affinity(off, def, tech float64) map[game.BattleCategory]float64 {
	return map[game.BattleCategory]float64{
		game.Offensive: off, game.Defensive: def, game.Technical: tech,
	}
}

var straightArt = []string{
	`====================`,
	`  >>>  >>>  >>>  >>>`,
	`====================`,
}

// Dibujos pensados para giro a la DERECHA; la izquierda se genera con MirrorArt
var fastCornerArt = []string{
	`____________        `,
	`____________\__     `,
	`               \    `,
	`                \   `,
	`                |   `,
	`                |   `,
}

var hairpinArt = []string{
	`__________________  `,
	`__________________\ `,
	`                  | `,
	`__________________/ `,
	`__________________  `,
}

var StartStraight = &game.Section{
	Name: SecStart, Dir: game.DirStraight, Length: 300,
	Affinity: affinity(1.0, 1.0, 1.0),
	Art:      straightArt,
}

var FastCorner = &game.Section{
	Name: SecFastCorner, Dir: game.DirRight, Length: 200,
	Features: []game.SectionFeature{game.Banking},
	Affinity: affinity(1.0, 0.9, 1.2),
	Art:      fastCornerArt, // derecha: tal cual
}

var MainStraight = &game.Section{
	Name: SecStraight, Dir: game.DirStraight, Length: 400,
	Affinity: affinity(1.2, 0.9, 0.9),
	Art:      straightArt,
}

var Hairpin = &game.Section{
	Name: SecHairpin, Dir: game.DirLeft, Length: 120,
	Features: []game.SectionFeature{game.Gutter},
	Affinity: affinity(0.9, 1.1, 1.2),
	Art:      game.MirrorArt(hairpinArt), // izquierda: espejo
}

// Orden del circuito
var Track = []*game.Section{StartStraight, FastCorner, MainStraight, Hairpin}
