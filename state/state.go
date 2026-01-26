package state

type GameState interface {
	Enter()
	Update()
	Draw()
	Exit()
}
