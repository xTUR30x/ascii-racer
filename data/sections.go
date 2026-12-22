package data

import "ascii-racer/game"

const (
	SecStart      = "Recta de Salida"
	SecFastCorner = "Curva Rápida"
	SecStraight   = "Recta Principal"
	SecCobbles    = "Adoquines"
	SecLongBanked = "Peraltada Larga"
	SecBlind      = "Curva "
	SecHairpin    = "Horquilla"
	SecFinish     = "Meta"
	SecHidden     = "???"
)

func affinity(off, def, tech float64) map[game.BattleCategory]float64 {
	return map[game.BattleCategory]float64{
		game.Offensive: off, game.Defensive: def, game.Technical: tech,
	}
}

// ---- Dibujos (curvas pensadas hacia la DERECHA; la izquierda se espeja) ----

var straightArt = []string{
	`====================`,
	`  >>>  >>>  >>>  >>>`,
	`====================`,
}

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

var cobbleArt = []string{
	`o.o.o.o.o.o.o__     `,
	`.o.o.o.o.o.o.o.\    `,
	`                \   `,
	`                 |  `,
	`                 |  `,
}

var bankedArt = []string{
	`______________      `,
	`______________\__   `,
	` / / / / / / /   \  `,
	`/ / / / / / /     \ `,
	`                  | `,
	`                  | `,
}

var FinishArt = []string{
	`#.#.#.#.#.#.#.#.#.#.`,
	`.#.#.#.#.#.#.#.#.#.#`,
	`#.#.#.#.#.#.#.#.#.#.`,
	`.#.#.#.#.#.#.#.#.#.#`,
}

var HiddenArt = []string{
	`       ?????        `,
	`      ?     ?       `,
	`            ?       `,
	`          ??        `,
	`         ?          `,
	`         .          `,
}

// ---- Secciones ----

var StartStraight = &game.Section{
	Name: SecStart, Dir: game.DirStraight, Length: 300,
	Affinity:     affinity(1.0, 1.0, 1.0),
	TypeAffinity: map[game.MoveType]float64{game.Smooth: 1.15, game.Brute: 0.90},
	Art:          straightArt,
}

var FastCorner = &game.Section{
	Name: SecFastCorner, Dir: game.DirRight, Length: 200,
	Features: []game.SectionFeature{game.Banking},
	Affinity: affinity(1.0, 0.9, 1.2),
	Art:      fastCornerArt,
}

var MainStraight = &game.Section{
	Name: SecStraight, Dir: game.DirStraight, Length: 400,
	Affinity: affinity(1.2, 0.9, 0.9),
	Art:      straightArt,
}

var Cobbles = &game.Section{
	Name: SecCobbles, Dir: game.DirRight, Length: 150,
	Features: []game.SectionFeature{game.Bumps},
	Affinity: affinity(0.9, 1.2, 1.0),
	Art:      cobbleArt,
}

var LongBanked = &game.Section{
	Name: SecLongBanked, Dir: game.DirLeft, Length: 350,
	Features: []game.SectionFeature{game.Banking},
	Affinity: affinity(0.9, 1.1, 1.3),
	Art:      game.MirrorArt(bankedArt),
}

var BlindCorner = &game.Section{
	Name: SecBlind, Dir: game.DirRight, Length: 180,
	Features: []game.SectionFeature{game.Blind},
	Affinity: affinity(0.8, 1.1, 1.1), // el Ofensivo se penaliza
	Art:      HiddenArt,               // la UI lo oculta hasta entrar
}

var FinishLine = &game.Section{
	Name: SecFinish, Dir: game.DirStraight, Length: 100,
	Affinity: affinity(1.0, 1.0, 1.0),
	Art:      FinishArt,
}

var Hairpin = &game.Section{
	Name: SecHairpin, Dir: game.DirLeft, Length: 120,
	Features: []game.SectionFeature{game.Gutter, game.Hairpin},
	Affinity: affinity(0.9, 1.1, 1.2),
	Art:      game.MirrorArt(hairpinArt),
}
