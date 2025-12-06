package tickets

import (
	"fmt"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func InitTicketsEvents() {
	SynergyNetClient.EventSlice.AddEvent("create_new_ticket", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {

		err := createTicketHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			fmt.Println("Error in createTicketHandler:", err)
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al crear ticket: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
	SynergyNetClient.EventSlice.AddEvent("get_tickets_by_persona", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {

		err := getTicketsByPersonaHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			fmt.Println("Error in getTicketsByPersonaHandler:", err)
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener tickets: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("get_tickets_employee", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := getTicketsEmployeeHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			fmt.Println("Error in getTicketsEmployeeHandler:", err)
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener tickets para empleado: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("tomar_ticket_empleado", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := takeTicketByEmployeeHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			fmt.Println("Error in takeTicketByEmployeeHandler:", err)
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al tomar ticket por empleado: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
}
