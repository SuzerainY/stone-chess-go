package chess

type Color uint8

const NumColors = 2

const (
	White Color = iota
	Black
)

const colorLetters = "wb"

func (c Color) Other() Color {
	return c ^ 1
}

func (c Color) String() string {
	return colorLetters[c : c+1]
}
