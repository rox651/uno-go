package services

import (
	"uno-game/domain/entities"
	"fmt"
)

type PlayerService struct{}

func NewPlayerService() *PlayerService {
	return &PlayerService{}
}

func removeItemFromCards(cards []*entities.Card, s int) []*entities.Card {
    return append(cards[:s], cards[s+1:]...)
}

func (playerService *PlayerService) CreatePlayers(playersCount int) (players []*entities.Player){

	players = []*entities.Player{} 
	emptyCards := []*entities.Card{}

	for i:=0; i < playersCount; i++{
		playerNumber := i+1
		playerName := fmt.Sprintf("Player #%d", playerNumber)

		player := &entities.Player{
			Name: playerName,
			Cards: emptyCards,
			Points: 0,
		}

		players = append(players, player)
	}


	return
}





func (playerService *PlayerService) DrawCards(player *entities.Player, deck []*entities.Card, cardsCount int) []*entities.Card {
	if cardsCount <= 0 || len(deck) == 0 {
		return deck
	}

	// If there are fewer cards in the deck than requested, draw as many as possible.
	if cardsCount > len(deck) {
		cardsCount = len(deck)
	}

	// Take cardsCount cards from the end of the deck (acting as the "top").
	startIndex := len(deck) - cardsCount
	drawnCards := deck[startIndex:]

	// Shrink deck.
	deck = deck[:startIndex]

	// Give all drawn cards to player.
	player.Cards = append(player.Cards, drawnCards...)

	return deck
}

func (playerService *PlayerService) RemoveCardFromPlayer(player *entities.Player, cardIndex int) (){
			newPlayerCards := removeItemFromCards(player.Cards,cardIndex) 
			player.Cards = newPlayerCards
}

func (playerService *PlayerService) IsPlayableCard(card *entities.Card, topCard *entities.Card) bool {
	if card == nil || topCard == nil {
		return false
	}

	if card.Value == "wild" || card.Value == "wild_+4" {
		return true
	}

	if card.Value == topCard.Value || card.Color == topCard.Color {
		return true
	}

	return false
}

func (playerService *PlayerService) GetPlayerCard(player *entities.Player, topCard *entities.Card) (*entities.Card, int, *entities.Card){
			var playerCardToUse *entities.Card
			var playerCardToUseIndex int
			
			for i, card := range player.Cards{
				if playerService.IsPlayableCard(card, topCard) && card.Value != "wild" && card.Value != "wild_+4" {
					playerCardToUse = card
					playerCardToUseIndex = i
					break
				}
			}

			if playerCardToUse == nil {
				for i, card := range player.Cards{
					if card.Value == "wild" || card.Value == "wild_+4" {
						playerCardToUse = card
						playerCardToUseIndex = i
						break
					}
				}
			}


			return playerCardToUse, playerCardToUseIndex, topCard
}

