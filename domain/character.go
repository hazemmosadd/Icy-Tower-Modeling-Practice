package domain

type Character struct {
	position        Position
	velocity        Velocity
	currentPlatform *Platform
}

func NewCharacter(platform *Platform) Character {
	return Character{
		position:        Position{x: WorldWidth / 2, y: 0},
		velocity:        Velocity{x: 0, y: 0},
		currentPlatform: platform,
	}
}

func (c *Character) SetPlatform(platform *Platform) {
	c.currentPlatform = platform
}

func (c *Character) MoveLeft() {
	c.velocity.x = -HorizontalSpeed
}

func (c *Character) MoveRight() {
	c.velocity.x = HorizontalSpeed
}

func (c *Character) StopMovingHorizontally() {
	c.velocity.x = 0
}

func (c *Character) Jump() {
	if c.currentPlatform == nil {
		return
	}
	c.velocity.y = JumpingSpeed
	c.currentPlatform = nil
}

func (c *Character) StopMovingVertically() {
	c.velocity.y = 0
}

func (c *Character) Tick(platforms []Platform) {
	prevPosition := c.position
	if c.currentPlatform != nil {
		c.velocity.y = 0
	} else {
		c.velocity.y -= Gravity
	}
	c.position.x += c.velocity.x
	c.position.y += c.velocity.y

	if c.currentPlatform == nil {
		for i := 0; i < len(platforms); i++ {
			if platforms[i].Position.y <= prevPosition.y && platforms[i].Position.y >= c.position.y && c.position.x >= platforms[i].Position.x && c.position.x <= platforms[i].Position.x+platforms[i].Width {
				c.LandOnPlatform(&platforms[i])
				break
			}
		}
	}

	if c.currentPlatform != nil {
		if c.position.x < c.currentPlatform.Position.x || c.position.x > c.currentPlatform.Position.x+c.currentPlatform.Width {
			c.Fall()
		}
	}
}

func (c *Character) LandOnPlatform(platform *Platform) {
	c.currentPlatform = platform
	c.position.y = c.currentPlatform.Position.Y()
	c.velocity.y = 0
}

func (c *Character) Fall() {
	c.currentPlatform = nil
}
