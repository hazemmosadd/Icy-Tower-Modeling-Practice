package domain

import (
	"math/rand/v2"
)

type Game struct {
	Platforms      []Platform
	character      Character
	survivalRegion SurvivalRegion
	Status         GameStatus
}

func NewGame() Game {
	platforms := generatePlatforms()
	return Game{
		Platforms:      platforms,
		character:      NewCharacter(&platforms[0]),
		survivalRegion: NewSurvivalRegion(SurvivalRegionWidth, SurvivalRegionHeight, Position{x: 0, y: 0}),
		Status:         GameStatusRunning,
	}
}

func (g *Game) Tick() {
	if g.Status != GameStatusRunning {
		return
	}
	if g.CharacterPosition().Y() >= SurvivalRegionActivationThreshold {
		g.SurvivalRegion().Activate()
	}

	g.character.Tick(g.Platforms)

	if g.survivalRegion.Active() {
		g.survivalRegion.Tick()
	}
	if g.character.position.y < g.survivalRegion.position.y {
		g.Status = GameStatusStopped
	}
}

// external usage layers methods (CLI, GUI)
func (g *Game) MoveLeft()               { g.character.MoveLeft() }
func (g *Game) MoveRight()              { g.character.MoveRight() }
func (g *Game) StopMovingHorizontally() { g.character.StopMovingHorizontally() }
func (g *Game) Jump()                   { g.character.Jump() }

func (g *Game) CharacterPosition() Position     { return g.character.position }
func (g *Game) SurvivalRegion() *SurvivalRegion { return &g.survivalRegion }
func (g *Game) IsRunning() bool                 { return g.Status == GameStatusRunning }

func (g *Game) Score() int {
	if g.character.currentPlatform == nil {
		return 0
	}
	return g.character.currentPlatform.Number
}

func generatePlatforms() []Platform {
	//todo : to be enhanced after v1
	firstPlatform := NewPlatform(Position{x: 0, y: 0}, WorldWidth, 1)
	platforms := make([]Platform, 0)
	platforms = append(platforms, firstPlatform)

	yPosition := SpaceBetweenPlatforms
	for i := 2; i <= NumberOfPlatforms; i++ {
		x := rand.IntN(MaxPlatformStart)
		y := yPosition
		possibleWidth := rand.IntN(MaxPlatformWidth) + MinPlatformWidth
		width := min(possibleWidth, WorldWidth-x)
		platform := NewPlatform(Position{x: x, y: y}, width, i)
		platforms = append(platforms, platform)
		yPosition += SpaceBetweenPlatforms
	}
	return platforms
}
