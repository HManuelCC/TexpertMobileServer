package auth

import (
	"encoding/json"
	"fmt"
	"go_containers/database"
	"go_containers/database/models"
	"go_containers/tokens"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func loginHandler(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var loginData models.LoginData

	fmt.Println("LoginHandler called with data:", event.Data.(string))

	err := json.Unmarshal([]byte(event.Data.(string)), &loginData)
	if err != nil {
		return fmt.Errorf("formato de credenaciales inválido")
	}
	fmt.Printf("Parsed login data: %+v\n", loginData)
	personaData, errorMsg, err := database.LoginUser(loginData.Correo, loginData.Password)
	if err != nil {
		return err
	}

	if errorMsg != "" {
		return fmt.Errorf("%s", errorMsg)
	}

	var eventData SynergyNetClient.Event = SynergyNetClient.Event{}
	eventData.Data = personaData
	eventData.Event = "generar_nuevo_token"

	err = conn.Send(eventData, nil, func(response SynergyNetClient.State) {
		fmt.Println("Login creado en go")
		var state SynergyNetClient.State = SynergyNetClient.State{}
		state.Status = true
		state.Message = "Login exitoso"
		state.Data = response.Data
		state.SendData(conn, messagePid, destination)
	})

	fmt.Println("After sending event to generate token, err:", err)

	if err != nil {
		return err
	}

	return nil
}

func registerHandler(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string, jwtSvc *tokens.JWTService) error {
	var registerData models.RegisterData

	err := json.Unmarshal([]byte(event.Data.(string)), &registerData)
	if err != nil {
		return err
	}

	idPersona, errorMsg, err := database.RegisterUser(registerData.Correo, registerData.Password, registerData.Nombres, registerData.ApPaterno, registerData.ApMaterno, registerData.Anydesk)
	if err != nil {
		return err
	}

	if errorMsg != "" {
		return fmt.Errorf("%s", errorMsg)
	}

	var eventData SynergyNetClient.Event = SynergyNetClient.Event{}
	eventData.Data = idPersona
	eventData.Event = "generar_nuevo_token"

	err = conn.Send(eventData, nil, func(response SynergyNetClient.State) {
		fmt.Println("Login creado en go")
		var state SynergyNetClient.State = SynergyNetClient.State{}
		state.Status = true
		state.Message = "Login exitoso"
		state.Data = response.Data
		state.SendData(conn, messagePid, destination)
	})
	if err != nil {
		return err
	}

	return nil
}

func getPersonaByIDHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var state SynergyNetClient.State = SynergyNetClient.State{}

	var datosPerona models.PersonaToken

	err := json.Unmarshal([]byte(data), &datosPerona)
	if err != nil {
		return err
	}

	idPersona := datosPerona.IDPersona

	persona, err := database.GetUserByID(idPersona)
	if err != nil {
		return err
	}

	state.Status = true
	state.Message = "Persona obtenida correctamente"
	state.Data = persona
	state.SendData(conn, messagePid, destination)
	return nil
}
