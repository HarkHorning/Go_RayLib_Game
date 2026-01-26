package gameCycle

import (
	"fmt"
	"main/graphic/animation"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type GameCycle struct {
	animation *animation.SpriteTester
}

func (s *GameCycle) Enter() {
	rl.TraceLog(rl.LogInfo, "Entering Gameplay State")
	fmt.Println("Enter GameCycle")
	s.animation = animation.NewSpriteTester()
}

func (s *GameCycle) Exit() {
	rl.TraceLog(rl.LogInfo, "Exiting Gameplay State")
}

func (s *GameCycle) Update() {
	if rl.IsKeyPressed(rl.KeyEnter) {
		fmt.Println("GameCycle")
		//nextState = &GameCycle{}
	}
	s.animation.TickAnimation()
}

func (s *GameCycle) Draw() {
	rl.ClearBackground(rl.Black)
	s.animation.Animate()
}
