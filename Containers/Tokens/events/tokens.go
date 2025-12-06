package events

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"tokenserver/handlers"
	"tokenserver/tokens"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func InitTokensEvents(jwtSvc *tokens.JWTService) {

	SynergyNetClient.EventSlice.AddEvent("refresh_token", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := handlers.RefreshTokenHandler(event.Data.(string), conn, messagePid, destination, jwtSvc)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al renovar tokens: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("generar_nuevo_token", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		var data = ""
		jsonData, err := json.Marshal(event.Data)
		if err != nil {
			data = event.Data.(string)
		} else {
			data = string(jsonData)
		}

		if data == "" {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al generar nuevo token: datos vacíos"
			state.Error = "datos vacíos"
			state.SendData(conn, messagePid, destination)
			return
		}

		err = handlers.GenerateNewTokenHandler(data, conn, messagePid, destination, jwtSvc)

		if err != nil {
			fmt.Println("Error al generar nuevo token: ", err.Error())
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al generar nuevo token: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("get_public_key_jwk", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		var state SynergyNetClient.State = SynergyNetClient.State{}
		publicKey, err := jwtSvc.GetPublicKeyJWK()
		if err != nil {
			state.Status = false
			state.Message = "Error al obtener la clave pública: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
			return
		}
		derBytes, err := x509.MarshalPKIXPublicKey(publicKey)
		if err != nil {
			state.Status = false
			state.Message = "Error al obtener la clave pública: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
			return
		}

		pemBytes := pem.EncodeToMemory(&pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: derBytes,
		})

		state.Status = true
		state.Message = "Clave pública obtenida correctamente"
		state.Data = string(pemBytes)

		state.SendData(conn, messagePid, destination)
	})
}
