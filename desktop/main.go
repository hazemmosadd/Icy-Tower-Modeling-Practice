// Icy Tower desktop — another usage layer over the domain.
//
// Native window via Ebitengine. Calls the same domain.Game methods as the
// CLI. Translates keyboard events into MoveLeft/MoveRight/Jump and draws
// the world as colored rectangles. Does NOT modify the domain.
//

package main

import (
	"fmt"
	"image/color"

	"Icy-tower/domain"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 800
)

// Game is the Ebitengine-side wrapper. It holds a pointer to the domain Game
// and implements ebiten.Game (Update, Draw, Layout).
type Game struct {
	domain *domain.Game
}

func (g *Game) Update() error {
	// Quit handling regardless of state.
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	// Restart on R when game over.
	if !g.domain.IsRunning() {
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			fresh := domain.NewGame()
			*g.domain = fresh
		}
		return nil
	}

	// Translate held-key state into domain calls. Ebitengine gives proper
	// key-state queries — no timeout hack needed like in the CLI.
	left := ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft)
	right := ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight)

	switch {
	case left && !right:
		g.domain.MoveLeft()
	case right && !left:
		g.domain.MoveRight()
	default:
		g.domain.StopMovingHorizontally()
	}

	// One-shot jump on key-press (not held).
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyW) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		g.domain.Jump()
	}

	g.domain.Tick()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Dark blue-grey background.
	screen.Fill(color.RGBA{20, 20, 35, 255})

	sr := g.domain.SurvivalRegion()
	bottomY := sr.BottomY()
	visibleHeight := sr.Height()

	// Draw platforms inside the visible slice.
	for _, p := range g.domain.Platforms {
		py := p.Position.Y()
		if py < bottomY || py > bottomY+visibleHeight {
			continue
		}
		sx, sy := worldToScreen(p.Position.X(), py, bottomY, visibleHeight)
		sw := worldXToScreenWidth(p.Width)
		platformColor := color.RGBA{120, 200, 130, 255}
		vector.DrawFilledRect(screen, float32(sx), float32(sy)-6, float32(sw), 6, platformColor, false)
	}

	// Draw the character.
	cp := g.domain.CharacterPosition()
	sx, sy := worldToScreen(cp.X(), cp.Y(), bottomY, visibleHeight)
	characterColor := color.RGBA{255, 110, 110, 255}
	vector.DrawFilledRect(screen, float32(sx)-10, float32(sy)-20, 20, 20, characterColor, false)

	// Status bar.
	ebitenutil.DebugPrint(screen, fmt.Sprintf("Score: %d   Status: %s", g.domain.Score(), g.domain.Status))

	// Game-over overlay.
	if !g.domain.IsRunning() {
		msg := fmt.Sprintf("GAME OVER\nFinal score: %d\n\nR = restart    Q = quit", g.domain.Score())
		ebitenutil.DebugPrintAt(screen, msg, screenWidth/2-90, screenHeight/2-30)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

// worldToScreen maps a world (x, y) to pixel coordinates inside the visible
// survival region. World y increases upward; screen y increases downward, so
// we flip vertically.
func worldToScreen(worldX, worldY, bottomY, visibleHeight int) (int, int) {
	sx := worldX * screenWidth / domain.WorldWidth
	relativeY := worldY - bottomY
	sy := screenHeight - (relativeY * screenHeight / visibleHeight)
	return sx, sy
}

func worldXToScreenWidth(worldW int) int {
	return worldW * screenWidth / domain.WorldWidth
}

func main() {
	game := domain.NewGame()
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Icy Tower")
	if err := ebiten.RunGame(&Game{domain: &game}); err != nil {
		fmt.Println("ebiten error:", err)
	}
}
