package database

import (
	"database/sql"
	"encoding/json"
	"go_containers/database/models"
)

func GetTicketsByPersona(idPersona int, estado int) ([]models.TicketSoporte, error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var comp string = "="

	if estado != 1 {
		comp = "<"
	}

	rows, err := db.Query(`
		SELECT T.ID_TICKET, 
		T.ID_SUCURSAL, 
		T.FECHA_INICIO, 
		T.FECHA_FINAL, 
		T.ESTADO, 
		T.ASUNTO, 
		T.DETALLE, 
		TP.ID_PERSONA,
		S.ALIAS,
		E.NOMBRE
		FROM TICKET T
		JOIN TICKET_has_PERSONA TP ON TP.ID_TICKET = T.ID_TICKET
		JOIN SUCURSAL S ON S.ID_SUCURSAL = T.ID_SUCURSAL
		JOIN EMPRESA E ON E.ID_EMPRESA = S.ID_EMPRESA
		WHERE TP.ID_PERSONA = ? AND T.ESTADO `+comp+` ?
		ORDER BY T.UPDATED DESC;
	`, idPersona, 2)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tickets []models.TicketSoporte = []models.TicketSoporte{}

	for rows.Next() {

		var fechaFinal sql.NullString

		var ticket models.TicketSoporte
		err := rows.Scan(&ticket.IDTicket, &ticket.IDSucursal, &ticket.FechaInicio, &fechaFinal, &ticket.Estado, &ticket.Asunto, &ticket.Detalle, &ticket.IDPersona, &ticket.SucursalAlias, &ticket.EmpresaNombre)

		if err != nil {
			return nil, err
		}

		if fechaFinal.Valid {
			ticket.FechaFinal = fechaFinal.String
		} else {
			ticket.FechaFinal = ""
		}

		tickets = append(tickets, ticket)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	jsondata, _ := json.Marshal(tickets)
	println("Tickets obtenidos:", string(jsondata))

	return tickets, nil
}

func GetTicketsForEmployee(idEmpleado int, idPersona int) ([]models.TicketEmpleadoSoporte, error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	/*
		type TicketEmpleadoSoporte struct {
		ID              int    `json:"id_ticket_empleado_soporte"`
		EmpresaNombre   string `json:"empresa_nombre"`
		Asunto          string `json:"asunto"`
		FechaCreacion   string `json:"fecha_creacion"`
		Estado          int    `json:"estado"`
		ClienteNombre   string `json:"cliente_nombre"`
		UltimoMensaje   string `json:"ultimo_mensaje"`
		RemitenteUltimo string `json:"remitente_ultimo"`
	}*/

	//Comparamos si el id de la persona que consulto es igual al id del ultimo mnesaje para saber si es cliente o empleado
	//0 mensaje de sistema, 1 cliente, 2 empleado
	rows, err := db.Query(`
		SELECT 
		T.ID_TICKET, 
		E.NOMBRE AS EMPRESA_NOMBRE, 
		T.ASUNTO, 
		T.FECHA_INICIO, 
		T.ESTADO, 
		CONCAT(P.NOMBRES, ' ', IFNULL(P.AP_PATERNO, ''), ' ', IFNULL(P.AP_MATERNO, '')) AS CLIENTE_NOMBRE,
		IFNULL(M.MENSAJE, '') AS ULTIMO_MENSAJE,
		CASE 
			WHEN M.ID_PERSONA = ? THEN 2 
			WHEN M.ID_PERSONA IS NULL THEN 0 
			ELSE 1 
		END AS REMITENTE_ULTIMO
		FROM TICKET T
		-- Joins de estructura (Sucursal, Empresa, Cliente)
		JOIN SUCURSAL S ON S.ID_SUCURSAL = T.ID_SUCURSAL
		JOIN EMPRESA E ON E.ID_EMPRESA = S.ID_EMPRESA
		JOIN TICKET_has_PERSONA TP ON TP.ID_TICKET = T.ID_TICKET
		JOIN PERSONA P ON P.ID_PERSONA = TP.ID_PERSONA
		LEFT JOIN EMPLEADO_has_TICKET ET ON ET.ID_TICKET = T.ID_TICKET

		-- --- INICIO DE LA SOLUCIÓN ---
		-- 1. Encontramos el ID del último mensaje por cada ticket
		LEFT JOIN (
			SELECT ID_TICKET, MAX(ID_MSJ) AS MAX_ID_MSJ
			FROM MENSAJE
			GROUP BY ID_TICKET
		) ULTIMO_MSJ ON ULTIMO_MSJ.ID_TICKET = T.ID_TICKET

		-- 2. Unimos la tabla MENSAJE solo con ese ID específico
		LEFT JOIN MENSAJE M ON M.ID_MSJ = ULTIMO_MSJ.MAX_ID_MSJ
		-- --- FIN DE LA SOLUCIÓN ---

		WHERE ET.ID_EMPLEADO = ? OR T.ESTADO = 0;
	`, idPersona, idEmpleado)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tickets []models.TicketEmpleadoSoporte = []models.TicketEmpleadoSoporte{}

	for rows.Next() {

		var fechaFinal sql.NullString

		var ticket models.TicketEmpleadoSoporte

		err := rows.Scan(&ticket.ID, &ticket.EmpresaNombre, &ticket.Asunto, &ticket.FechaCreacion, &ticket.Estado, &ticket.ClienteNombre, &ticket.UltimoMensaje, &ticket.RemitenteUltimo)

		if err != nil {
			return nil, err
		}

		if fechaFinal.Valid {
			ticket.FechaCreacion = fechaFinal.String
		} else {
			ticket.FechaCreacion = ""
		}

		tickets = append(tickets, ticket)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tickets, nil
}

func TakeTicketByEmployee(idTicket int, idEmpleado int) error {
	db, err := connectToMySQL()
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(`
		INSERT INTO EMPLEADO_has_TICKET (ID_EMPLEADO, ID_TICKET)
		VALUES (?, ?);
	`, idEmpleado, idTicket)

	if err != nil {
		return err
	}

	var idPersona int

	err = db.QueryRow(`SELECT ID_PERSONA FROM EMPLEADO WHERE ID_EMPLEADO = ?`, idEmpleado).Scan(&idPersona)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO MENSAJE VALUES (ID_MSJ,'!Que tal! He tomado el ticket y pronto me pondré en contacto contigo.', ?, ?, NOW(), 0)
	`, idPersona, idTicket)

	if err != nil {
		return err
	}

	return nil
}
