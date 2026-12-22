package data

import "ascii-racer/game"

var Viper = &game.Car{
	Name:         "Viper",
	DriveTrain:   game.RWD,
	Style:        game.Offensive,
	Speed:        250,
	Weight:       1250,
	Stats:        game.CarStats{Offensive: 1.2, Defensive: 1.0, Technical: 0.9},
	TypeBonus:    map[game.MoveType]float64{game.Brute: 1.10, game.Dirty: 1.10},
	MaxResources: game.Resources{Tires: 100, Brakes: 100},
	Art: []string{
		`   _____    `,
		` _/_|_|_\__ `,
		`'-(_)--(_)-'`,
	},
	Moveset: BalancedSet,
}

var NissanR32 = &game.Car{
	Name:         "Nissan R32",
	DriveTrain:   game.AWD,
	Style:        game.Technical,
	Speed:        253,
	Weight:       1300,
	Stats:        game.CarStats{Offensive: 0.9, Defensive: 1.1, Technical: 1.2},
	TypeBonus:    map[game.MoveType]float64{game.Savage: 1.10, game.Brute: 1.10},
	MaxResources: game.Resources{Tires: 110, Brakes: 90},
	Art: []string{
		`    ___     `,
		` __/_|_\___ `,
		`'-(_)--(_)-'`,
	},
	Moveset: AggressiveSet,
}

var AllCars = []*game.Car{Viper, NissanR32}
