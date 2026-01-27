package gameCycle

import (
	"fmt"
	"main/creatures/player"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type GameCycle struct {
	player player.Player
}

func (s *GameCycle) Enter() {
	rl.TraceLog(rl.LogInfo, "Entering Gameplay State")
	fmt.Println("Enter GameCycle")
	s.player = *player.CreatePlayer(rl.Vector2{X: float32(rl.GetScreenWidth() / 2), Y: float32(rl.GetScreenHeight() / 2)})
}

func (s *GameCycle) Exit() {
	rl.TraceLog(rl.LogInfo, "Exiting Gameplay State")
}

func (s *GameCycle) Update() {
	if rl.IsKeyPressed(rl.KeyEnter) {
		fmt.Println("GameCycle")
		//nextState = &GameCycle{}
	}
	s.player.Update()
}

func (s *GameCycle) Draw() {
	rl.ClearBackground(rl.Black)
	s.player.Draw()
}
