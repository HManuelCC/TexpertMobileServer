package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"supportmobileserver/tools"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func LoginHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "login_persona"
	event.Data = string(body)
	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response.Data)
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(err)
		w.Write([]byte(strings.Split(err.Error(), ":")[1]))
		return
	}
}

func RegisterHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "register_persona"
	event.Data = string(body)
	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response.Data)
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(err)
		w.Write([]byte(strings.Split(err.Error(), ":")[1]))
		return
	}
}

func RefreshTokenHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	body, err := tools.GetRequestBody(r)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	var event SynergyNetClient.Event
	event.Event = "refresh_token"
	event.Data = string(body)
	err = conn.Send(event, nil, func(response SynergyNetClient.State) {
		if response.Status {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response.Data)
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(err)
		w.Write([]byte(strings.Split(err.Error(), ":")[1]))
		return
	}
}
