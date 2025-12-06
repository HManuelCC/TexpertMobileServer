package tickets

import (
	"encoding/json"
	"fmt"
	"go_containers/database"
	"go_containers/database/models"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func createTicketHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	fmt.Println("CreateTicketHandler called with data:", data)
	var state SynergyNetClient.State = SynergyNetClient.State{}

	var datosTicket models.TicketSoporte

	err := json.Unmarshal([]byte(data), &datosTicket)
	if err != nil {
		return err
	}

	_, err = database.InertarTicketSoporte(datosTicket)
	if err != nil {
		return err
	}

	state.Status = true
	state.Message = "Ticket creado correctamente"
	// state.Data = ticketCreado (si es necesario enviar datos adicionales)
	state.SendData(conn, messagePid, destination)

	fmt.Println("Ticket creado exitosamente y respuesta enviada")

	return nil
}

func getTicketsByPersonaHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	fmt.Println("getTicketsByPersonaHandler called with data:", data)
	var state SynergyNetClient.State = SynergyNetClient.State{}

	var personaData struct {
		IDPersona int `json:"id_persona"`
		Estado    int `json:"estado"`
	}

	err := json.Unmarshal([]byte(data), &personaData)
	if err != nil {
		return err
	}

	tickets, err := database.GetTicketsByPersona(personaData.IDPersona, personaData.Estado)
	if err != nil {
		fmt.Println("Error al obtener tickets de la persona:", err)
		return err
	}

	state.Status = true
	state.Message = "Tickets obtenidos correctamente"
	state.Data = tickets
	state.SendData(conn, messagePid, destination)

	fmt.Println("Tickets obtenidos exitosamente y respuesta enviada")

	return nil
}

func getTicketsEmployeeHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var state SynergyNetClient.State = SynergyNetClient.State{}

	var empleadoData struct {
		IDEmpleado int `json:"id_empleado"`
		IDPersona  int `json:"id_persona"`
	}

	err := json.Unmarshal([]byte(data), &empleadoData)
	if err != nil {
		return err
	}

	tickets, err := database.GetTicketsForEmployee(empleadoData.IDEmpleado, empleadoData.IDPersona)
	if err != nil {
		fmt.Println("Error al obtener tickets para empleado:", err)
		return err
	}

	state.Status = true
	state.Message = "Tickets para empleado obtenidos correctamente"
	state.Data = tickets
	state.SendData(conn, messagePid, destination)

	return nil
}

func takeTicketByEmployeeHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	fmt.Println("takeTicketByEmployeeHandler called with data:", data)
	var state SynergyNetClient.State = SynergyNetClient.State{}

	var takeTicketData struct {
		IDTicket   int `json:"id_ticket"`
		IDEmpleado int `json:"id_empleado"`
	}

	err := json.Unmarshal([]byte(data), &takeTicketData)
	if err != nil {
		return err
	}

	err = database.TakeTicketByEmployee(takeTicketData.IDTicket, takeTicketData.IDEmpleado)
	if err != nil {
		fmt.Println("Error al tomar ticket por empleado:", err)
		return err
	}

	state.Status = true
	state.Message = "Ticket tomado por empleado correctamente"
	state.SendData(conn, messagePid, destination)

	fmt.Println("Ticket tomado por empleado exitosamente y respuesta enviada")

	return nil
}
