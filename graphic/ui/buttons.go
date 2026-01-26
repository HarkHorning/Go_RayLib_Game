package ui

import (
	"main/state"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Button interface {
	CheckClick()
	Draw()
}

type Btn struct {
	Label     string
	State     state.GameState
	Padding   int
	Size      int
	P         rl.Vector2
	Rectangle rl.Rectangle
	Selected  bool
}

func NewBtn(label string, state state.GameState, padding int, size int, p rl.Vector2) *Btn {
	r, p := getDimensions(label, padding, size, p)
	return &Btn{
		Label:     label,
		State:     state,
		Padding:   padding,
		Size:      size,
		P:         p,
		Rectangle: r,
		Selected:  false,
	}
}

func (b *Btn) CheckClick() {
	if rl.CheckCollisionPointRec(rl.GetMousePosition(), b.Rectangle) {
		b.Selected = true
		if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			state.NextState = b.State
		}
	} else {
		b.Selected = false
	}
}

func (b *Btn) Draw() {
	if b.Selected {
		rl.DrawRectangleLinesEx(b.Rectangle, 4, rl.LightGray)
	}
	rl.DrawText(b.Label, int32(b.P.X+float32(b.Padding)), int32(b.P.Y+float32(b.Padding)), int32(b.Size), rl.LightGray)
}

func getDimensions(text string, padding int, size int, p rl.Vector2) (rl.Rectangle, rl.Vector2) {
	d := rl.MeasureTextEx(rl.GetFontDefault(), text, float32(size), float32(2))
	origin := rl.Vector2{X: p.X - d.X/2, Y: p.Y - d.Y/2}
	width := d.X
	height := d.Y
	return rl.Rectangle{
			X:      origin.X - float32(padding),
			Y:      origin.Y - float32(padding),
			Width:  width + float32(padding)*2,
			Height: height + float32(padding)*2},
		origin
}
