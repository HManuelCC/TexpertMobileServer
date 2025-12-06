package messages

import SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"

func InitMessageEvents() {

	SynergyNetClient.EventSlice.AddEvent("get_messages_by_ticket", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := getMessagesByTicketHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener mensajes: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}

	})

	SynergyNetClient.EventSlice.AddEvent("insert_new_message", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := insertNewMessageHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al insertar nuevo mensaje: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
}
