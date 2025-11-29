package entities

type Color string

const (
	BLACK Color = "black"
	BLUE Color = "blue"
	RED Color = "red"
	YELLOW Color = "yellow"
	GREEN Color = "green"

)

type Card struct {
	Color Color
	Value string 
	DisplayValue string
}
