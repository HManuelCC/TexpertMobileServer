package database

import (
	"fmt"
	"go_containers/database/models"
	"strconv"
)

func GetMessagesByTicket(ticketID int, personaID int) (messages []models.Message, err error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	fmt.Println(personaID, "  ", ticketID)

	rows, err := db.Query(`
		SELECT ID_MSJ, MENSAJE, ID_PERSONA, ID_TICKET, FECHA_ENVIO, CASE WHEN ID_PERSONA = ? THEN 1 ELSE 2 END AS ES_MIO
		FROM MENSAJE
		WHERE ID_TICKET = ?;
	`, personaID, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var msg models.Message
		err := rows.Scan(&msg.ID, &msg.Msj, &msg.IDPersona, &msg.IDTicket, &msg.Fecha, &msg.Sender)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}
func InsertNewMessage(messageData struct {
	Msj       string `json:"message"`
	IDPersona string `json:"id_persona"`
	IDTicket  string `json:"id_ticket"`
	Fecha     string `json:"fecha"`
}) (models.Message, error) {
	db, err := connectToMySQL()
	if err != nil {
		return models.Message{}, err
	}
	defer db.Close()

	_, err = db.Exec(`
		INSERT INTO MENSAJE (MENSAJE, ID_PERSONA, ID_TICKET, FECHA_ENVIO)
		VALUES (?, ?, ?, NOW());
	`, messageData.Msj, messageData.IDPersona, messageData.IDTicket)
	if err != nil {
		print("Error al insertar nuevo mensaje:", err)
		return models.Message{}, err
	}

	rows, err := db.Query(`
		SELECT ID_MSJ, MENSAJE, ID_PERSONA, ID_TICKET, FECHA_ENVIO, CASE WHEN ID_PERSONA = ? THEN 2 ELSE 1 END AS ES_MIO
		FROM MENSAJE
		WHERE ID_TICKET = ?;
	`, messageData.IDPersona, messageData.IDTicket)

	if err != nil {
		return models.Message{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var msg models.Message
		err := rows.Scan(&msg.ID, &msg.Msj, &msg.IDPersona, &msg.IDTicket, &msg.Fecha, &msg.Sender)
		if err != nil {
			return models.Message{}, err
		}
		if msg.Msj == messageData.Msj {
			msg.IDPersona, _ = strconv.Atoi(messageData.IDPersona)
			return msg, nil
		}
	}

	if err = rows.Err(); err != nil {
		return models.Message{}, err
	}

	return models.Message{}, nil
}
