package models

type Message struct {
	ID        int    `json:"id_message"`
	Msj       string `json:"message"`
	IDPersona int    `json:"id_persona"`
	IDTicket  int    `json:"id_ticket"`
	Fecha     string `json:"fecha"`
	Sender    int    `json:"sender"` // 1 if the message is from the requester, 2 if from support staff
}
