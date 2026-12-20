package main

import (
	"fmt"

	"ascii-racer/data"
	"ascii-racer/game"
)

func main() {
	game.EnableANSI()
	fmt.Print(game.AltScreenOn)
	defer fmt.Print(game.AltScreenOff)

	race := &game.Race{
		Track:   data.Track,
		Player:  game.NewCarState(data.Viper, game.Left),
		Rival:   game.NewCarState(data.NissanR32, game.Right),
		RivalAI: game.AIOffensive,
	}

	race.RunRace()

	fmt.Print("\n Pulsa Enter para salir...")
	for game.ReadKey() != game.KeyEnter {
	}
}
