package domain

type Platform struct {
	Position Position
	Width    int
	Number   int
}

func NewPlatform(position Position, width, number int) Platform {
	return Platform{
		Position: position,
		Width:    width,
		Number:   number,
	}
}
