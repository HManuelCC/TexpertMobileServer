package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"supportmobileserver/tools"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func GetEmpresasSucursalesHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "get_empresas_sucursales"
	event.Data = body

	fmt.Println("Sending event to get empresas sucursales")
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

func GetOpinionesSucursalesHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "get_opiniones_sucursales"
	event.Data = body

	fmt.Println("Sending event to get opiniones sucursales")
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

func GetProdServByEmpresaHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "get_prodserv_by_empresa"
	event.Data = body

	fmt.Println("Sending event to get productos y servicios by empresa")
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

func SearchEmpresaSucursalByNameHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "search_empresa_sucursal_by_name"
	event.Data = body

	fmt.Println("Sending event to search empresa or sucursal by name")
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
