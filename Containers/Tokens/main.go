package main

import (
	"crypto/rand"
	"crypto/rsa"
	"log"
	"tokenserver/events"
	"tokenserver/tokens"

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

	events.InitTokensEvents(JwtSvc)
	_ = SynergyNetClient.NewClient("192.168.1.45", "4430", "SupportTokenServer", nil, true)

	select {}
}
