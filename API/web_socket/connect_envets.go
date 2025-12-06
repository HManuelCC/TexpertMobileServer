package websocket

import (
	"log"

	socketio "github.com/googollee/go-socket.io"
)

func ConnectEvents(server *socketio.Server) {

	// Definimos qué pasa cuando alguien se conecta
	server.OnConnect("/", func(s socketio.Conn) error {
		s.SetContext("")
		log.Println("¡Nuevo cliente conectado!", s.ID())
		return nil
	})

	// Ejemplo de un evento personalizado (ej. "mensaje")

	// Definimos qué pasa al desconectarse
	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		log.Println("Cliente desconectado:", reason)
	})

	// IMPORTANTE: Manejo de errores del socket
	server.OnError("/", func(s socketio.Conn, e error) {
		log.Println("Error de socket:", e)
	})

}
