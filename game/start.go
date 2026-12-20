package game

import (
	"fmt"
	"math"
	"time"
)

const StartGapScale = 10.0 // diferencia de Speed × esto = metros de ventaja

// StartGap: el coche con más Speed sale líder. Empate = puerta con puerta (0).
func (r *Race) StartGap() float64 {
	diff := r.Player.Car.Speed - r.Rival.Car.Speed
	return clamp(-diff*StartGapScale, -MaxGap, MaxGap)
}

// NextSection: la sección que viene después de la actual (nil si es la última)
func (r *Race) NextSection() *Section {
	if r.Current+1 < len(r.Track) {
		return r.Track[r.Current+1]
	}
	return nil
}

// RunStart: semáforo + arrancada animada
func (r *Race) RunStart() {
	fmt.Print(HideCursor)
	defer fmt.Print(ShowCursor) // se ejecuta al salir de la función, pase lo que pase

	r.Gap = r.StartGap()
	next := r.NextSection() // se declara al principio para usarla en todos los Render

	const baseX = 2  // posición en parrilla
	const leadX = 30 // dónde acaba el coche de delante
	trailX := leadX - int(math.Abs(r.Gap)*ColsPerMeter)

	finalP, finalR := leadX, leadX
	if r.Gap > 0 {
		finalP = trailX // el jugador va detrás
	} else {
		finalR = trailX // el rival va detrás
	}

	// 1) Cuenta atrás
	for lit := 0; lit <= 3; lit++ {
		r.Render(Scene{Banner: lights(lit), Status: "Arrancada",
			PlayerX: baseX, RivalX: baseX, Next: next})
		time.Sleep(700 * time.Millisecond)
	}

	// 2) Arrancada: los coches aceleran hasta su posición final
	const frames = 30
	for f := 1; f <= frames; f++ {
		p := float64(f) / frames
		e := p * (2 - p) // aceleración fuerte al inicio y suave al final
		px := baseX + int(float64(finalP-baseX)*e)
		rx := baseX + int(float64(finalR-baseX)*e)
		r.Render(Scene{Banner: goLights(), Status: "Arrancada",
			PlayerX: px, RivalX: rx, Offset: f * 3, Next: next})
		time.Sleep(60 * time.Millisecond)
	}

	// 3) Resultado de la salida
	msg := "Puerta con puerta"
	if r.Gap > 0 {
		msg = r.Rival.Car.Name + " sale líder"
	} else if r.Gap < 0 {
		msg = r.Player.Car.Name + " sale líder"
	}
	r.Render(Scene{Banner: msg, Status: "Salida",
		PlayerX: finalP, RivalX: finalR, Offset: frames * 3,
		Next: next})
	r.AddLog("Salida: " + msg)
	time.Sleep(1500 * time.Millisecond)
}
