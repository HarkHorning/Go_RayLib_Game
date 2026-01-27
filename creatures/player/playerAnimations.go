package player

import (
	"main/graphic/animation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type PlayerAnimations struct {
	Idling           animation.Animation
	Walking          animation.Animation
	Jumping          animation.Animation
	Dying            animation.Animation
	Colliding        animation.Animation
	CurrentAnimation animation.Animation
	Sprite           rl.Texture2D
}

func NewPlayerAnimations() *PlayerAnimations {

	texture := rl.LoadTexture("assets/char_gnome_32.png")

	return &PlayerAnimations{
		Idling:           *animation.NewIdleAnimation(),
		Walking:          *animation.NewWalkAnimation(),
		CurrentAnimation: *animation.NewIdleAnimation(),
		Sprite:           texture,
	}
}

func (p *PlayerAnimations) TickAnimation() {
	p.CurrentAnimation.Tick()
}

func (p *PlayerAnimations) Animate(pos rl.Vector2) {
	s := p.CurrentAnimation.GetFrame(5)
	wH := rl.Vector2{X: float32(128), Y: float32(128)}
	r := rl.Rectangle{X: pos.X, Y: pos.Y, Width: wH.X / 2, Height: wH.Y / 2}
	rl.DrawTexturePro(p.Sprite, s, r, rl.Vector2Zero(), float32(0), rl.White)
}
