package state

var CurrentState GameState
var NextState GameState

type State struct {
	currentState GameState
}

func (s *State) ChangeState(newState GameState) {
	if s.currentState != nil {
		s.currentState.Exit()
	}
	s.currentState = newState
	s.currentState.Enter()
}

func (s *State) Update() {
	if s.currentState != nil {
		s.currentState.Update()
	}
}

func (s *State) Draw() {
	if s.currentState != nil {
		s.currentState.Draw()
	}
}
