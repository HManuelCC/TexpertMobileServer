package handlers

import (
	"encoding/json"
	"net/http"
	"supportmobileserver/tools"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func CreateTicketHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	var event SynergyNetClient.Event
	event.Event = "create_new_ticket"
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	event.Data = string(body)

	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Ticket created successfully"))
		} else {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(response.Message))
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
}

func GetTicketsByPersonaHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	var event SynergyNetClient.Event
	event.Event = "get_tickets_by_persona"
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	event.Data = string(body)

	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response.Data)
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(response.Message))
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
}

func GetTicketsEmployeeHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	var event SynergyNetClient.Event
	event.Event = "get_tickets_employee"
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	event.Data = string(body)

	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response.Data)
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(response.Message))
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
}

func TakeTicketByEmployeeHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	var event SynergyNetClient.Event
	event.Event = "tomar_ticket_empleado"
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	event.Data = string(body)

	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Ticket taken successfully"))
		} else {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(response.Message))
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
}

func GetMessagesByTicketHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	var event SynergyNetClient.Event
	event.Event = "get_messages_by_ticket"
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	event.Data = string(body)

	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response.Data)
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(response.Message))
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}
}
