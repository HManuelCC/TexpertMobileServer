package chat

import (
	"encoding/json"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
	socketio "github.com/googollee/go-socket.io"
)

func InitChatEvents(server *socketio.Server, synergyNet *SynergyNetClient.Client) {

	server.OnEvent("/", "join_ticket", func(s socketio.Conn, msg string) {
		print("Uniendose al ticket: ", msg, "\n")
		s.Join(msg)
	})

	server.OnEvent("/", "leave_ticket", func(s socketio.Conn, msg string) {
		print("Saliendo del ticket: ", msg, "\n")
		s.Leave(msg)
	})

	server.OnEvent("/", "send_message", func(s socketio.Conn, message string) {
		var messageData struct {
			Msj       string `json:"message"`
			IDPersona string `json:"id_persona"`
			IDTicket  string `json:"id_ticket"`
			Fecha     string `json:"fecha"`
		}

		err := json.Unmarshal([]byte(message), &messageData)
		if err != nil {
			println("Error al parsear el mensaje:", err.Error())
			return
		}

		print("Mensaje recibido para el ticket ", messageData.IDTicket, ": ", messageData.Msj, "\n")

		var event SynergyNetClient.Event = SynergyNetClient.Event{}
		event.Event = "insert_new_message"
		event.Data = message

		err = synergyNet.Send(event, nil, func(response SynergyNetClient.State) {
			if response.Status {
				println("Mensaje insertado correctamente en la base de datos.")
				server.BroadcastToRoom("/", messageData.IDTicket, "new_message", response.Data)
			} else {
				println("Error al insertar el mensaje en la base de datos:", response.Message)
			}
		})

		if err != nil {
			println("Error al enviar el evento al servidor SynergyNet:", err.Error())
			return
		}

	})
}
