package player

import rl "github.com/gen2brain/raylib-go/raylib"

func (p *Player) SetState(state int) {

}

func (p *Player) CheckCollision() {

}

func (p *Player) CheckMovement() {
	if rl.IsKeyDown(rl.KeyRight) {
		p.Pos.X++
	} else if rl.IsKeyDown(rl.KeyLeft) {
		p.Pos.X--
	}
}
