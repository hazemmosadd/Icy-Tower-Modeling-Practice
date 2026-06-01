package domain

// character values
const (
	HorizontalSpeed = 13
	Gravity         = 3
	JumpingSpeed    = 40
)

// survival region values
const (
	MovingUpSpeed                     = 3
	SurvivalRegionWidth               = 1000
	SurvivalRegionHeight              = 1000
	SurvivalRegionActivationThreshold = SurvivalRegionHeight * 8 / 10
)

// world layout
const (
	WorldWidth = 1000
)

// platform constraints
const (
	NumberOfPlatforms     = 100
	SpaceBetweenPlatforms = 150
	MaxPlatformStart      = WorldWidth * 6 / 10
	MaxPlatformWidth      = 450
	MinPlatformWidth      = 200
)

type GameStatus string

const (
	GameStatusRunning GameStatus = "running"
	GameStatusStopped GameStatus = "stopped"
)

type Position struct {
	x int
	y int
}

// Getters so external packages (CLI, GUI, web) can read coordinates.
func (p Position) X() int { return p.x }
func (p Position) Y() int { return p.y }

type Velocity struct {
	x int
	y int
}
