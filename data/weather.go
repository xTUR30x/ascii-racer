package data

import "ascii-racer/game"

// Efectos de cada clima. Todo lo que no pongas es neutro (x1.0).
var WeatherRules = game.WeatherTable{
	game.Sunny: {
		Description: "Pista seca: sin efectos",
	},
	game.Rainy: {
		Description: "Lluvia: neumáticos +25%, Ofensivos -15%",
		ByCategory: map[game.BattleCategory]float64{
			game.Offensive: 0.85,
			game.Defensive: 1.10,
		},
		ByMove: map[*game.Move]float64{
			LateBraking:    0.80, // frenar tarde en mojado es una locura
			HandbrakeDrift: 1.20, // derrapar con agua es más fácil
		},
		TiresMult: 1.25,
		ByType:    map[game.MoveType]float64{game.Savage: 1.10, game.Smooth: 1.10},
	},
	game.Windy: {
		Description: "Viento: Técnicos -10%, el Rebufo casi no funciona",
		ByCategory: map[game.BattleCategory]float64{
			game.Technical: 0.90,
		},
		ByMove: map[*game.Move]float64{
			Slipstream: 0.60, // el viento dispersa la estela
		},
	},
	game.Foggy: {
		Description: "Niebla: no ves la próxima sección, Ofensivos -10%",
		ByCategory: map[game.BattleCategory]float64{
			game.Offensive: 0.90,
			game.Technical: 1.05,
		},
		ByMove: map[*game.Move]float64{
			DiveBomb: 0.80, // lanzarte a ciegas es arriesgado
		},
		HideWith: BlindCorner,
	},
}
