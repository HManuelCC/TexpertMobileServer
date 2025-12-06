package messages

import (
	"encoding/json"
	"fmt"
	"go_containers/database"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func getMessagesByTicketHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {

	var state SynergyNetClient.State = SynergyNetClient.State{}

	var ticketData struct {
		IDTicket  int `json:"id_ticket"`
		IDPersona int `json:"id_persona"`
	}

	err := json.Unmarshal([]byte(data), &ticketData)

	if err != nil {
		return err
	}

	messages, err := database.GetMessagesByTicket(ticketData.IDTicket, ticketData.IDPersona)

	if err != nil {
		fmt.Println("Error al obtener mensajes por ticket:", err)
		return err
	}

	state.Status = true
	state.Message = "Mensajes obtenidos correctamente"
	state.Data = messages
	state.SendData(conn, messagePid, destination)
	return nil
}

func insertNewMessageHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {

	var state SynergyNetClient.State = SynergyNetClient.State{}

	var messageData struct {
		Msj       string `json:"message"`
		IDPersona string `json:"id_persona"`
		IDTicket  string `json:"id_ticket"`
		Fecha     string `json:"fecha"`
	}

	err := json.Unmarshal([]byte(data), &messageData)

	if err != nil {
		return err
	}

	msj, err := database.InsertNewMessage(messageData)

	if err != nil {
		fmt.Println("Error al insertar nuevo mensaje:", err)
		return err
	}

	state.Status = true
	state.Message = "Mensaje insertado correctamente"
	state.Data = msj
	state.SendData(conn, messagePid, destination)
	return nil
}
