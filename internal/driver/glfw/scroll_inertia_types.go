package glfw

// scrollStopMask reports which scroll axes have ended.
type scrollStopMask uint8

const (
	scrollStopVertical scrollStopMask = 1 << iota
	scrollStopHorizontal
)
