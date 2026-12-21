package game

import (
	"fmt"
	"math"
	"time"
)

func (r *Race) StartGap() float64 {
	gain := StraightGain(r.Player.Car, r.Rival.Car, r.Track[r.Current].Length)
	return clamp(-gain, -MaxGap, MaxGap)
}

// NextSection: la sección que viene después de la actual (nil si es la última)
func (r *Race) NextSection() *Section {
	if r.Current+1 < len(r.Track) {
		return r.Track[r.Current+1]
	}
	return nil
}

func (r *Race) RunStart() {
	fmt.Print(HideCursor)
	defer fmt.Print(ShowCursor)

	r.Gap = r.StartGap()
	next := r.NextSection()

	const baseX = 2
	const leadX = 30
	trailX := leadX - int(math.Abs(r.Gap)*ColsPerMeter)

	finalP, finalR := leadX, leadX
	if r.Gap > 0 {
		finalP = trailX
	} else {
		finalR = trailX
	}

	for lit := 0; lit <= 3; lit++ {
		r.Render(Scene{Banner: lights(lit), Status: "Arrancada",
			PlayerX: baseX, RivalX: baseX, Next: next})
		time.Sleep(700 * time.Millisecond)
	}

	const frames = 30
	for f := 1; f <= frames; f++ {
		p := float64(f) / frames
		e := p * (2 - p)
		px := baseX + int(float64(finalP-baseX)*e)
		rx := baseX + int(float64(finalR-baseX)*e)
		r.Render(Scene{Banner: goLights(), Status: "Arrancada",
			PlayerX: px, RivalX: rx, Offset: f * 3, Next: next})
		time.Sleep(60 * time.Millisecond)
	}

	msg := "Puerta con puerta"
	if r.Gap > 0 {
		msg = r.Rival.Car.Name + " sale líder"
	} else if r.Gap < 0 {
		msg = r.Player.Car.Name + " sale líder"
	}
	r.AddLog(fmt.Sprintf("Salida: %s %.0f vs %s %.0f km/h",
		r.Player.Car.Name, StraightSpeed(r.Player.Car),
		r.Rival.Car.Name, StraightSpeed(r.Rival.Car)))
	r.AddLog("  " + msg)
	r.Render(Scene{Banner: msg, Status: "Salida",
		PlayerX: finalP, RivalX: finalR, Offset: frames * 3, Next: next})
	time.Sleep(1500 * time.Millisecond)
}
