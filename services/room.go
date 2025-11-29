package services


import (
	"uno-game/domain/entities"
	"time"
	"fmt"
	"math/rand"
	"strings"
)


type RoomService struct {
	deckService   *DeckService
	playerService *PlayerService
}

func NewRoomService() *RoomService {
	return &RoomService{
		deckService:   NewDeckService(),
		playerService: NewPlayerService(),
	}
}

func (roomService *RoomService) InitializeRoom(playersCount int)*entities.Room{
	deck := roomService.deckService.CreateDeck()
	roomService.deckService.ShuffleDeck(deck)
	players := roomService.playerService.CreatePlayers(playersCount)

	roomService.DealCards(players, deck)

	room := &entities.Room{
		Players: players,
		Direction: "normal",
		Deck: deck,
		RemainingCards: []*entities.Card{},
		CurrentTurn: 0,
	}

	return room
}

func (roomService *RoomService) DealCards(players []*entities.Player, 
	deck []*entities.Card) (){

	const cardsPerPlayer = 7

	for i := range players{
		start := i * cardsPerPlayer 
		end := start + cardsPerPlayer

		players[i].Cards = deck[start:end] 
	}
}


func (roomService *RoomService) StartGame(room *entities.Room){
	fmt.Println("Starting game...")
	fmt.Println("-----------------\n")
	rand.Seed(time.Now().UnixNano())
	roomService.InitializeRemainingCards(room)

	for !roomService.IsGameOver(room){
			playerToPlay := room.Players[room.CurrentTurn]

			lastRemaningCardsIndex := len(room.RemainingCards)-1
			lastRemaningCard := room.RemainingCards[lastRemaningCardsIndex]

			var playerCard *entities.Card
			var playerCardIndex int

			isHuman := playerToPlay.Name == "Player #1"

			if isHuman {
				fmt.Printf("Top card: %s %s\n", lastRemaningCard.Color, lastRemaningCard.DisplayValue)

				hasPlayable := false
				for _, card := range playerToPlay.Cards {
					if roomService.playerService.IsPlayableCard(card, lastRemaningCard) {
						hasPlayable = true
						break
					}
				}

				if !hasPlayable {
					fmt.Println("You have no playable cards. Drawing 1 card...")
					roomService.RefillDeckIfEmpty(room)
					room.Deck = roomService.playerService.DrawCards(playerToPlay, room.Deck, 1)
					roomService.NextTurn(room)
					time.Sleep(2 * time.Second)
					continue
				}

				for {
					fmt.Println("Your hand:")
					for i, card := range playerToPlay.Cards {
						fmt.Printf("[%d] %s %s\n", i, card.Color, card.DisplayValue)
					}

					fmt.Println("Enter the INDEX of the card you want to play:")
					var choice int
					fmt.Scan(&choice)

					if choice < 0 || choice >= len(playerToPlay.Cards) {
						fmt.Println("Invalid choice, try again.")
						continue
					}

					selectedCard := playerToPlay.Cards[choice]
					if !roomService.playerService.IsPlayableCard(selectedCard, lastRemaningCard) {
						fmt.Println("That card is not playable, try again.")
						continue
					}

					playerCard = selectedCard
					playerCardIndex = choice
					break
				}
			} else {
				playerCard, playerCardIndex, _ = roomService.playerService.GetPlayerCard(playerToPlay, lastRemaningCard)
			}

			fmt.Println(playerToPlay.Name)
			fmt.Println("Card in the table")
			fmt.Println("-----------------")
			fmt.Println(lastRemaningCard)
			fmt.Println("-----------------\n")
			fmt.Println("Card")
			fmt.Println(playerCard)
			fmt.Println("---------------\n")

			if playerToPlay != nil && playerCard != nil {
				roomService.RefillDeckIfEmpty(room)

				roomService.playerService.RemoveCardFromPlayer(playerToPlay, playerCardIndex)

				switch playerCard.Value {
				case "reverse":
					roomService.ChangeDirection(room)
					fmt.Println("Change direction")
					fmt.Println("---------------\n")
				case "wild":
					chosenColor := roomService.chooseColor(isHuman)
					roomService.ChangeColor(room, chosenColor)
					roomService.NextTurn(room)
					fmt.Printf("Wild (color chosen: %s)\n", chosenColor)
					fmt.Println("---------------\n")
				case "wild_+4":
					chosenColor := roomService.chooseColor(isHuman)
					roomService.ChangeColor(room, chosenColor)
					roomService.NextTurn(room)
					fmt.Printf("Wild +4 (color chosen: %s)\n", chosenColor)
					fmt.Println("---------------\n")
					room.Deck = roomService.playerService.DrawCards(playerToPlay, room.Deck, 4)
				case "draw_two":
					roomService.NextTurn(room)
					fmt.Println("Draw two")
					fmt.Println("---------------\n")
					room.Deck = roomService.playerService.DrawCards(playerToPlay, room.Deck, 2)
				case "skip":
					roomService.NextTurn(room)
					fmt.Println("Skip")
					fmt.Println("---------------\n")
				default:
				}

				room.RemainingCards = append(room.RemainingCards, playerCard)
				roomService.ChangeColor(room, playerCard.Color)
				roomService.NextTurn(room)
				fmt.Println("Normal behavior")
				fmt.Println("---------------\n")
			}else{
				roomService.RefillDeckIfEmpty(room)
				room.Deck = roomService.playerService.DrawCards(playerToPlay, room.Deck, 1)
				roomService.NextTurn(room)
				fmt.Println("No card to play")
				fmt.Println("---------------\n")
			}


			time.Sleep(5 * time.Second)		

	}

	fmt.Println("Game over!")
	winner := roomService.GetWinner(room)
	if winner != nil {
		fmt.Printf("Winner: %s\n", winner.Name)
	}
	fmt.Println("-----------------\n")
}

func (roomService *RoomService) ChangeDirection(room *entities.Room) (){
	if room.Direction == "normal" {
		room.Direction = "reverse"
		return
	}

	room.Direction = "normal"
}


func (roomService *RoomService) ChangeColor(room *entities.Room, color entities.Color) (){
	room.Color = color
}

func (roomService *RoomService) chooseColor(isHuman bool) entities.Color {
	if isHuman {
		for {
			fmt.Println("Choose a color (red, blue, green, yellow):")
			var input string
			fmt.Scan(&input)
			switch strings.ToLower(input) {
			case "red":
				return entities.RED
			case "blue":
				return entities.BLUE
			case "green":
				return entities.GREEN
			case "yellow":
				return entities.YELLOW
			default:
				fmt.Println("Invalid color, try again.")
			}
		}
	}

	colors := []entities.Color{entities.RED, entities.BLUE, entities.GREEN, entities.YELLOW}
	return colors[rand.Intn(len(colors))]
}

func (roomService *RoomService) InitializeRemainingCards(room *entities.Room) (){
	lastDeckIndex := len(room.Deck)-1
	lastDeckCard := room.Deck[lastDeckIndex]

	room.RemainingCards = append(room.RemainingCards, lastDeckCard)
	roomService.ChangeColor(room, lastDeckCard.Color)
}

func (roomService *RoomService) IsGameOver(room *entities.Room) bool{
	for _, player := range room.Players {
		if len(player.Cards) == 0 {
			return true
		}
	}
	return false
}

func (roomService *RoomService) GetWinner(room *entities.Room) *entities.Player {
	for _, player := range room.Players {
		if len(player.Cards) == 0 {
			return player
		}
	}
	return nil
}

func (roomService *RoomService) RefillDeckIfEmpty(room *entities.Room) {
	if len(room.Deck) > 0 {
		return
	}

	if len(room.RemainingCards) <= 1 {
		return
	}

	lastIndex := len(room.RemainingCards) - 1
	tableCard := room.RemainingCards[lastIndex]

	newDeck := room.RemainingCards[:lastIndex]

	room.RemainingCards = []*entities.Card{tableCard}

	roomService.deckService.ShuffleDeck(newDeck)
	room.Deck = newDeck
}

func (roomService *RoomService) NextTurn(room *entities.Room){

	playersCount := len(room.Players)
	if playersCount == 0 {
		return
	}

	if room.Direction == "normal"{
		room.CurrentTurn = (room.CurrentTurn + 1) % playersCount
	}else{
		room.CurrentTurn = (room.CurrentTurn - 1 + playersCount) % playersCount
	}
}


