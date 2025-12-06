package main

import (
	"crypto/rand"
	"crypto/rsa"
	"go_containers/events/auth"
	"go_containers/events/empresas"
	"go_containers/events/messages"
	"go_containers/events/tickets"
	"go_containers/tokens"
	"log"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

var JwtSvc *tokens.JWTService = &tokens.JWTService{}

func main() {

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	publicKey := &privateKey.PublicKey

	JwtSvc.PrivateKey = privateKey
	JwtSvc.PublicKey = publicKey
	JwtSvc.Issuer = "SupportMobileServer"

	log.Println("Claves RSA generadas y JWTService inicializado.")
	auth.InitAuthEvents(JwtSvc)
	//events.InitTokensEvents(JwtSvc)
	empresas.InitEmpresasEvents()
	tickets.InitTicketsEvents()
	messages.InitMessageEvents()
	_ = SynergyNetClient.NewClient("192.168.1.45", "4430", "SupportMobileService", nil, true)

	select {}
}
