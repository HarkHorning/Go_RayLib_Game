package player

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	OnGround = iota
	Walking
	Jumping
	Dying
	Colliding
)

type _ interface {
	SetState(int)
	CheckCollision()
	CheckMovement()
}

type Player struct {
	Pos       rl.Vector2
	Animation PlayerAnimations
}

func CreatePlayer(pos rl.Vector2) *Player {
	return &Player{
		Pos:       pos,
		Animation: *NewPlayerAnimations(),
	}
}

func (p *Player) Update() {
	p.CheckMovement()
	p.Animation.TickAnimation()
}

func (p *Player) Draw() {
	p.Animation.Animate(p.Pos)
}
