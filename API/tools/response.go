package tools

import (
	"encoding/json"
	"net/http"
)

func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	var dataToEncode interface{}

	// Usamos un 'type switch' para comprobar el tipo concreto del payload.
	switch v := payload.(type) {

	// --- Lógica principal ---
	case string:

		var raw json.RawMessage

		if err := json.Unmarshal([]byte(v), &raw); err == nil {

			dataToEncode = raw
		} else {
			dataToEncode = map[string]string{"mensaje": v}
		}

	default:

		dataToEncode = v
	}

	// --- Lógica de envío (sin cambios) ---
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(dataToEncode)
}
