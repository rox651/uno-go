package main

import (
	"uno-game/services"
)

func main(){
	roomService := services.NewRoomService()
	
	room := roomService.InitializeRoom(4)
	
	roomService.StartGame(room)






}
