package animation

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	Repeat = iota
	Once
)

type Animation struct {
	Width         int8
	Height        int8
	Start         int8
	End           int8
	Current       int8
	Step          int8
	AnimationType int8
	SPD           float32
	Remaining     float32
}

func (a *Animation) Tick() {
	dt := rl.GetFrameTime()
	a.Remaining -= dt
	if a.Remaining <= 0.0 {
		a.Remaining = a.SPD
		a.Current += a.Step
		if a.Current > a.End {
			if a.AnimationType == Repeat {
				a.Current = a.Start
			} else {
				a.Current = a.End
			}
		} else if a.Current < a.Start {
			if a.AnimationType == Repeat {
				a.Current = a.End
			} else {
				a.Current = a.Start
			}
		}
	}
}

func (a *Animation) GetFrame(numFramesPerRow int8) rl.Rectangle {
	x := (a.Current % numFramesPerRow) * a.Width
	y := (a.Current / numFramesPerRow) * a.Height
	return rl.Rectangle{
		X:      float32(x),
		Y:      float32(y),
		Width:  float32(a.Width),
		Height: float32(a.Height)}
}
