package handlers

import (
	"encoding/json"
	"fmt"
	"tokenserver/tokens"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func RefreshTokenHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string, jwtSvc *tokens.JWTService) error {

	var state SynergyNetClient.State = SynergyNetClient.State{}

	var token *tokens.TokenPair

	err := json.Unmarshal([]byte(data), &token)

	if err != nil {
		return err
	}

	token, err = jwtSvc.RenewTokens(token.RefreshToken)

	if err != nil {
		return err
	}

	state.Status = true
	state.Message = "Tokens renovados correctamente"
	state.Data = token
	state.SendData(conn, messagePid, destination)
	return nil
}

func GenerateNewTokenHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string, jwtSvc *tokens.JWTService) error {

	var state SynergyNetClient.State = SynergyNetClient.State{}

	var token *tokens.TokenPair

	token, err := jwtSvc.GenerateTokens(data)

	if err != nil {
		return err
	}

	state.Status = true
	state.Message = "Nuevo token generado correctamente"
	state.Data = token
	fmt.Println("Regresando estado:", destination)
	state.SendData(conn, messagePid, destination)
	return nil
}
