package domain

type SurvivalRegion struct {
	width    int
	height   int
	position Position
	active   bool
}

func NewSurvivalRegion(width int, height int, position Position) SurvivalRegion {
	return SurvivalRegion{
		width:    width,
		height:   height,
		position: position,
		active:   false,
	}
}

func (s *SurvivalRegion) Tick() {
	s.position.y += MovingUpSpeed
}

func (s *SurvivalRegion) Activate() {
	s.active = true
}

func (s *SurvivalRegion) Position() Position { return s.position }
func (s *SurvivalRegion) Width() int         { return s.width }
func (s *SurvivalRegion) Height() int        { return s.height }
func (s *SurvivalRegion) BottomY() int       { return s.position.y }
func (s *SurvivalRegion) TopY() int          { return s.position.y + s.height }
func (s *SurvivalRegion) Active() bool       { return s.active }
