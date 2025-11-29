package services


import (
	"uno-game/domain/entities"
	"strings"
	"math/rand"
	"time"
)

type DeckService struct {}

func NewDeckService() *DeckService {
	return &DeckService{}
}

func (deckService *DeckService) CreateDeck() (deck []*entities.Card){

	colors := []entities.Color{"blue", "green", "red", "yellow"}
	cardValues := []string{"0","1","2","3","4","5","6","7","8","9","skip","reverse","draw_two"}
	specialCardValues := []string{"wild","wild_+4"}

	deck = []*entities.Card{}
	
	for i:=0; i < len(colors); i++{
		cardColor := colors[i]

		for j:=0; j < len(cardValues); j++{
			cardValue := cardValues[j]
			cardValueToDisplay := strings.ReplaceAll(cardValue, "_", "")

			card := &entities.Card{
				Color: cardColor,
				Value: cardValue,
				DisplayValue: cardValueToDisplay,
			}


			deck = append(deck, card)

			if cardValue != "0" {
				deck = append(deck, card)
			} 
			
		}
	}


	for i:=0; i < 4; i++{
		for j:=0; j < len(specialCardValues); j++{
			cardColor := entities.BLACK
			cardValue := specialCardValues[j]
			cardValueToDisplay := strings.ReplaceAll(cardValue, "_", "")

			card := &entities.Card{
				Color: cardColor,
				Value: cardValue,
				DisplayValue: cardValueToDisplay,
			}

			deck = append(deck, card)
		}
	}



	return 

}

func (deckService *DeckService) ShuffleDeck(deck []*entities.Card) {
   r := rand.New(rand.NewSource(time.Now().Unix()))
   for n := len(deck); n > 0; n-- {
      randIndex := r.Intn(n)
      deck[n-1], deck[randIndex] = deck[randIndex], deck[n-1]
   }

}




