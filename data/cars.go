package data

import "ascii-racer/game"

var Viper = &game.Car{
	Name:         "Viper",
	Style:        game.Offensive,
	Speed:        1.05,
	Stats:        game.CarStats{Offensive: 1.2, Defensive: 1.0, Technical: 0.9},
	MaxResources: game.Resources{Tires: 100, Brakes: 100},
	Art: []string{
		`   _____    `,
		` _/_|_|_\__ `,
		`'-(_)--(_)-'`,
	},
	Moveset: standardMoveset(),
}

var NissanR32 = &game.Car{
	Name:         "Nissan R32",
	Style:        game.Technical,
	Speed:        1.00,
	Stats:        game.CarStats{Offensive: 0.9, Defensive: 1.1, Technical: 1.2},
	MaxResources: game.Resources{Tires: 110, Brakes: 90},
	Art: []string{
		`    ___     `,
		` __/_|_\___ `,
		`'-(_)--(_)-'`,
	},
	Moveset: standardMoveset(),
}

var AllCars = []*game.Car{Viper, NissanR32}
