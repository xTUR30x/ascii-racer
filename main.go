package main

import (
	"fmt"

	"ascii-racer/data"
	"ascii-racer/game"
)

func main() {
	circuit := data.CoastCircuit

	// Se valida ANTES de abrir la pantalla del juego para que el error se vea
	if err := circuit.Validate(data.Viper, data.NissanR32); err != nil {
		fmt.Println("Error en la pista:", err)
		return
	}

	game.EnableANSI()
	fmt.Print(game.AltScreenOn)
	defer fmt.Print(game.AltScreenOff)

	race := game.NewRace(circuit, data.WeatherRules,
		data.Viper, data.NissanR32, game.AIOffensive)

	race.RunRace()

	fmt.Print("\n Pulsa Enter para salir...")
	for game.ReadKey() != game.KeyEnter {
	}
}
