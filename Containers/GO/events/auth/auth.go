package auth

import (
	"fmt"
	"go_containers/tokens"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func InitAuthEvents(jwtSvc *tokens.JWTService) {
	SynergyNetClient.EventSlice.AddEvent("login_persona", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := loginHandler(event, conn, messagePid, destination)

		fmt.Println("Login event handler returned, err:", err)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error en login: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("register_persona", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := registerHandler(event, conn, messagePid, destination, jwtSvc)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error en registro: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
	SynergyNetClient.EventSlice.AddEvent("get_persona_by_token_data", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := getPersonaByIDHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener persona: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
}
