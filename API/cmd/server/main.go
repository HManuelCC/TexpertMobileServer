package main

import (
	"log"
	"net/http"
	"time"

	"supportmobileserver/router"
	"supportmobileserver/router/midelware"
	websocket "supportmobileserver/web_socket"
	"supportmobileserver/web_socket/chat"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
	"github.com/golang-jwt/jwt/v5"
	socketio "github.com/googollee/go-socket.io"
)

func main() {
	startServer("8080")
}

func startServer(port string) {
	server := socketio.NewServer(nil)

	conn := SynergyNetClient.NewClient("localhost", "443", "SupportMobileServer", nil, true)

	websocket.ConnectEvents(server)
	chat.InitChatEvents(server, conn)

	// 2. Ejecutamos el servidor de sockets en segundo plano (Goroutine)
	// Esto es vital para que no bloquee el resto de tu código
	go func() {
		if err := server.Serve(); err != nil {
			log.Fatalf("Error al iniciar socketio: %s\n", err)
		}
	}()
	defer server.Close()

	var midelware midelware.JWTAuth = midelware.JWTAuth{}
	go get_private_key_jwk(conn, &midelware)
	r := router.CreateRouterAuth(conn, &midelware)
	router.CreateProtectedRouter(conn, &midelware, r)
	r.Handle("/socket.io/", server)
	log.Printf("Servidor API levantado en http://localhost:%s\n", port)

	log.Fatal(http.ListenAndServe(":"+port, r))
}
func get_private_key_jwk(conn *SynergyNetClient.Client, midelware *midelware.JWTAuth) {
	time.Sleep(2 * time.Second)
	var publicKeyEvent SynergyNetClient.Event = SynergyNetClient.Event{}
	publicKeyEvent.Event = "get_public_key_jwk"

	err := conn.Send(publicKeyEvent, nil, func(response SynergyNetClient.State) {
		if response.Status {
			pub, err := jwt.ParseRSAPublicKeyFromPEM([]byte(response.Data.(string)))
			if err != nil {
				log.Fatalf("Error al parsear la clave pública: %s\n", err.Error())
			}
			midelware.PublicKey = pub
			log.Println("Clave pública cargada en el middleware: ", response.Data.(string))
		} else {
			log.Fatalf("Error al obtener la clave pública JWK: %s\n", response.Message)
			panic(response.Message)
		}
	})
	if err != nil {
		go get_private_key_jwk(conn, midelware)
		log.Fatalf("Error enviando evento para obtener clave pública JWK: %s\n", err.Error())
		panic(err)
	}
}
