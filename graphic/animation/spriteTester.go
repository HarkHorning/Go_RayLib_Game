package animation

import rl "github.com/gen2brain/raylib-go/raylib"

type _ interface {
	TickAnimation()
	Animate()
}

type SpriteTester struct {
	WH     rl.Vector2
	R      rl.Rectangle
	Sprite rl.Texture2D
	Idle   Animation
}

func NewSpriteTester() *SpriteTester {

	wH := rl.Vector2{X: float32(128), Y: float32(128)}
	r := rl.Rectangle{X: float32(rl.GetScreenWidth()/2) - wH.X/2, Y: float32(rl.GetScreenHeight()/2) - wH.Y/2, Width: wH.X / 2, Height: wH.Y / 2}
	texture := rl.LoadTexture("assets/char_gnome_32.png")

	return &SpriteTester{
		WH:     wH,
		R:      r,
		Sprite: texture,
		Idle:   *NewIdleAnimation(),
	}
}

func (sT *SpriteTester) TickAnimation() {
	sT.Idle.Tick()
}

func (sT *SpriteTester) Animate() {
	s := sT.Idle.GetFrame(5)
	rl.DrawTexturePro(sT.Sprite, s, sT.R, rl.Vector2Zero(), float32(0), rl.White)
}
