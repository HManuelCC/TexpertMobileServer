package handlers

import (
	"encoding/json"
	"net/http"
	"supportmobileserver/router/midelware"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func GetPersonaHandler(w http.ResponseWriter, r *http.Request, conn *SynergyNetClient.Client) {
	userData := r.Context().Value(midelware.UserIDKey).(string)
	var event SynergyNetClient.Event
	event.Event = "get_persona_by_token_data"
	event.Data = userData
	err := conn.Send(event, nil, func(response SynergyNetClient.State) {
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
