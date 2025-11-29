package entities

type Room struct {
	Players []*Player
	Direction string
	Deck []*Card 
	RemainingCards []*Card
	Color Color
	CurrentTurn int
}
