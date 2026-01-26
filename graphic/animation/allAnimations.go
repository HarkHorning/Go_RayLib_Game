package animation

func NewIdleAnimation() *Animation {
	return &Animation{
		Width:         int8(32),
		Height:        int8(32),
		Start:         int8(0),
		End:           int8(4),
		Current:       int8(0),
		Step:          int8(1),
		AnimationType: Repeat,
		SPD:           float32(0.2),
		Remaining:     float32(0.2),
	}
}

func NewWalkAnimation() *Animation {
	return &Animation{}
}

func NewDeathAnimation() *Animation {
	return &Animation{}
}
