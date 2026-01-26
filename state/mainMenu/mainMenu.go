package mainMenu

import (
	"fmt"
	"main/graphic/ui"

	rl "github.com/gen2brain/raylib-go/raylib"

	gC "main/state/gameCycle"
)

type MainMenuState struct {
	btns []ui.Button
}

func (s *MainMenuState) Enter() {

	b1 := ui.NewBtn(
		"START GAME", &gC.GameCycle{}, 4, 28,
		rl.Vector2{
			X: float32(rl.GetScreenWidth() / 2),
			Y: float32(rl.GetScreenHeight() / 2),
		},
	)

	s.btns = []ui.Button{
		b1,
	}

	fmt.Println("Enter Menu State")
}

func (s *MainMenuState) Update() {
	for _, btn := range s.btns {
		btn.CheckClick()
	}
}

func (s *MainMenuState) Draw() {
	rl.ClearBackground(rl.Pink)
	// draw title here
	for _, btn := range s.btns {
		btn.Draw()
	}
}

func (s *MainMenuState) Exit() {
	fmt.Println("Exiting Menu State")
}
