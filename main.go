package main

import (
	s "main/state"

	mM "main/state/mainMenu"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type _ interface {
	Enter()
	Update()
	Draw()
	Exit()
}

func main() {

	rl.InitWindow(800, 450, "MUSEUM RAIDER")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	s.CurrentState = &mM.MainMenuState{}
	s.CurrentState.Enter()

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		if s.NextState != nil {
			s.CurrentState.Exit()
			s.CurrentState = s.NextState
			s.CurrentState.Enter()
			s.NextState = nil // Reset the next state
		}

		s.CurrentState.Update()
		s.CurrentState.Draw()

		rl.EndDrawing()
	}
}
