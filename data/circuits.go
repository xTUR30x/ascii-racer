package data

import "ascii-racer/game"

// Las probabilidades son pesos relativos. No hace falta que sumen 1.

var SunCircuit = &game.Circuit{
	Name: "Autódromo del Sol",
	Sections: []*game.Section{
		StartStraight, FastCorner, MainStraight, BlindCorner, Hairpin, FinishLine,
	},
	WeatherOdds: map[game.Weather]float64{
		game.Sunny: 0.7, game.Windy: 0.2, game.Rainy: 0.1,
	},
}

var CoastCircuit = &game.Circuit{
	Name: "Circuito Costero",
	Sections: []*game.Section{
		StartStraight, FastCorner, MainStraight, BlindCorner, Hairpin, FinishLine,
	},
	WeatherOdds: map[game.Weather]float64{
		game.Sunny: 0.4, game.Rainy: 0.3, game.Windy: 0.2, game.Foggy: 0.1,
	},
}

var MistValley = &game.Circuit{
	Name: "Valle de la Niebla",
	Sections: []*game.Section{
		StartStraight, Cobbles, MainStraight, BlindCorner, LongBanked, Hairpin, FinishLine,
	},
	WeatherOdds: map[game.Weather]float64{
		game.Rainy: 0.5, game.Foggy: 0.2, game.Sunny: 0.1,
	},
}

// AllCircuits sirve para el futuro menú de selección de pista
var AllCircuits = []*game.Circuit{SunCircuit, CoastCircuit, MistValley}
