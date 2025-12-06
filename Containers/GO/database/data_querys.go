package database

import (
	"database/sql"
	"fmt"
	"go_containers/database/models"
	"strings"
)

func GetUserByID(idPersona int) (models.Persona, error) {
	db, err := connectToMySQL()
	if err != nil {
		return models.Persona{}, err
	}
	defer db.Close()

	var persona models.Persona
	row := db.QueryRow(`
		SELECT ID_PERSONA, CORREO, NOMBRES, AP_PATERNO, AP_MATERNO, EMP, ANYDESK
		FROM PERSONA
		WHERE id_persona = ?;
	`, idPersona)

	var anydesk sql.NullString
	var apmaterno sql.NullString

	err = row.Scan(&persona.ID, &persona.Correo, &persona.Nombres, &persona.ApPaterno, &apmaterno, &persona.Emp, &anydesk)
	if err != nil {
		return models.Persona{}, err
	}

	rows, err := db.Query(`
		SELECT LADA, TELEFONO
		FROM TELEFONO
		WHERE ID_PERSONA = ?;
	`, idPersona)

	if err != nil && err != sql.ErrNoRows {
		return models.Persona{}, err
	}

	defer rows.Close()

	for rows.Next() {

		var telefono models.Telefono

		err := rows.Scan(&telefono.Lada, &telefono.Telefono)

		if err != nil {
			return models.Persona{}, err
		}

		persona.Telefonos = append(persona.Telefonos, telefono)
	}

	if err = rows.Err(); err != nil {
		return models.Persona{}, err
	}

	if apmaterno.Valid {
		persona.ApMaterno = apmaterno.String
	} else {
		persona.ApMaterno = ""
	}

	if anydesk.Valid {
		persona.Anydesk = anydesk.String
	} else {
		persona.Anydesk = ""
	}

	if persona.Emp != 0 {
		//Buscamos el id de el empleado asociado
		rowEmp := db.QueryRow(`
			SELECT ID_EMPLEADO
			FROM EMPLEADO
			WHERE ID_PERSONA = ?;
		`, persona.ID)

		var idEmpleado sql.NullInt64
		err = rowEmp.Scan(&idEmpleado)
		if err != nil && err != sql.ErrNoRows {
			return models.Persona{}, err
		}
		if idEmpleado.Valid {
			persona.IDEmpleado = int(idEmpleado.Int64)
		} else {
			persona.IDEmpleado = 0
		}
	}

	return persona, nil
}

func GetEmpresasSucursales(userCoords models.UserCords) ([]models.Sucursal, error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT 
		S.ID_SUCURSAL,
		S.ALIAS,
		E.NOMBRE,
		E.ID_EMPRESA,
		P.CORREO,
		P.ID_PERSONA,
		ST_Distance_Sphere(C.COORDENADAS, POINT(?, ?)) AS distancia_metros,
		ST_Y(C.COORDENADAS) AS latitud,
		ST_X(C.COORDENADAS) AS longitud
		FROM SUCURSAL AS S
		JOIN EMPRESA AS E ON E.ID_EMPRESA = S.ID_EMPRESA
		JOIN PERSONA AS P ON P.ID_PERSONA = S.ID_PERSONA
		JOIN COORDENADAS AS C ON C.ID_SUCURSAL = S.ID_SUCURSAL
		HAVING distancia_metros <= 50000
		ORDER BY distancia_metros ASC;
	`, userCoords.Longitud, userCoords.Latitud)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var sucursales []models.Sucursal

	for rows.Next() {
		var distancia sql.NullFloat64
		var sucursal models.Sucursal
		err := rows.Scan(&sucursal.IDSucursal, &sucursal.Alias, &sucursal.Empresa.Nombre, &sucursal.Empresa.IDEmpresa, &sucursal.Encargado.Correo, &sucursal.Encargado.ID, &distancia, &sucursal.Coordenadas.Latitud, &sucursal.Coordenadas.Longitud)
		if err != nil {
			return nil, err
		}
		if distancia.Valid {
			sucursal.DistanciaKm = distancia.Float64 / 1000.0
		} else {
			sucursal.DistanciaKm = 0.0
		}
		sucursales = append(sucursales, sucursal)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	for i, sucursal := range sucursales {
		rowsTel, err := db.Query(`
			SELECT LADA, TELEFONO
			FROM TELEFONO
			WHERE ID_PERSONA = ?;
		`, sucursal.Encargado.ID)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		defer rowsTel.Close()

		for rowsTel.Next() {

			var telefono models.Telefono

			err := rowsTel.Scan(&telefono.Lada, &telefono.Telefono)

			if err != nil {
				return nil, err
			}

			sucursales[i].Encargado.Telefonos = append(sucursales[i].Encargado.Telefonos, telefono)
		}

		if err = rowsTel.Err(); err != nil {
			return nil, err
		}
		//Obtenemos la informacion extra de la empresa
		rowsExtraInfo, err := db.Query(`
			SELECT ID_EXTRA_INFO, ID_EMPRESA,ABOUT_US
			FROM EXTRA_EMPRESA_INFO WHERE ID_EMPRESA = ?;`, sucursal.Empresa.IDEmpresa)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		defer rowsExtraInfo.Close()

		var extraInfo models.ExtraInfoEmp

		for rowsExtraInfo.Next() {
			err := rowsExtraInfo.Scan(&extraInfo.IDExtraInfoEmp, &extraInfo.IDEmpresa, &extraInfo.About)
			if err != nil {
				return nil, err
			}
		}

		if err = rowsExtraInfo.Err(); err != nil {
			return nil, err
		}

		sucursales[i].Empresa.ExtraInfo = extraInfo

		//Obtenemos los horarios de la sucursal

		rowsHorarios, err := db.Query(`
				SELECT ID_HORARIO, DIA, HORA_INICIO, HORA_FIN
				FROM HORARIOS
				WHERE ID_SUCURSAL = ?;
			`, sucursal.IDSucursal)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		defer rowsHorarios.Close()

		for rowsHorarios.Next() {
			var horario models.Horario
			err := rowsHorarios.Scan(&horario.ID, &horario.Dia, &horario.HoraInicio, &horario.HoraFin)
			if err != nil {
				return nil, err
			}
			sucursales[i].Horarios = append(sucursales[i].Horarios, horario)
		}

		if err = rowsHorarios.Err(); err != nil {
			return nil, err
		}

		//obtenemos la puntuacion de la sucursal
		rowPuntuacion := db.QueryRow(`
			SELECT IFNULL(AVG(TG.PUNTOS),0.0) AS PROMEDIO FROM TICKET_GRADES TG
			JOIN TICKET TS ON TS.ID_TICKET = TG.ID_TICKET
			WHERE TS.ID_SUCURSAL = ?;
		`, sucursal.IDSucursal)

		var puntuacion sql.NullFloat64

		err = rowPuntuacion.Scan(&puntuacion)
		if err != nil {
			fmt.Println("Error al obtener la puntuacion: ", err)
			return nil, err
		}

		if puntuacion.Valid {
			sucursales[i].Puntuacion = puntuacion.Float64
		} else {
			sucursales[i].Puntuacion = 0.0
		}
	}

	return sucursales, nil
}

func InertarTicketSoporte(ticket models.TicketSoporte) (int, error) {

	db, err := connectToMySQL()
	if err != nil {
		return 0, err
	}
	defer db.Close()

	_, err = db.Exec(`SET @p_mensaje = NULL`)
	if err != nil {
		return 0, err
	}

	_, err = db.Exec(`SET @p_id_salida = NULL`)
	if err != nil {
		return 0, err
	}

	_, err = db.Exec(`
		CALL NEW_TICKET(?,?,?,?,@p_id_salida,@p_mensaje);
	`, ticket.IDPersona, ticket.Asunto, ticket.Detalle, ticket.IDSucursal)
	if err != nil {
		return 0, err
	}

	fmt.Println(`
		CALL NEW_TICKET(?,?,?,?,@p_id_salida,@p_mensaje);
	`, ticket.IDPersona, ticket.Asunto, ticket.Detalle, ticket.IDSucursal)

	var errorMsgSql sql.NullString
	var idTicket sql.NullInt64

	var message string

	// Leer valores OUT
	row := db.QueryRow(`SELECT @p_mensaje, @p_id_salida;`)
	err = row.Scan(&errorMsgSql, &idTicket)
	if err != nil {
		return 0, err
	}

	if errorMsgSql.Valid {
		message = errorMsgSql.String

	}
	fmt.Println("Mensaje de salida al crear ticket:", message)

	if !idTicket.Valid && message != "" {

		return 0, fmt.Errorf("%s", message)
	}
	if idTicket.Int64 == 0 {
		return 0, fmt.Errorf("error al crear ticket: %s", message)
	}

	return int(idTicket.Int64), nil
}

func SearchEmpresaSucursalByName(searchTerm string) ([]models.Sucursal, error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	//Obtenermos las sucursales que coincidan con el termino de busqueda o las sucursales por descripcion de servicio/producto
	searchTermLower := strings.ToLower(searchTerm)
	rows, err := db.Query(`
		SELECT 
		S.ID_SUCURSAL,
		S.ALIAS,
		E.NOMBRE,
		E.ID_EMPRESA,
		P.CORREO,
		P.ID_PERSONA
		FROM SUCURSAL AS S
		JOIN EMPRESA AS E ON E.ID_EMPRESA = S.ID_EMPRESA
		JOIN PERSONA AS P ON P.ID_PERSONA = S.ID_PERSONA
		JOIN COORDENADAS AS C ON C.ID_SUCURSAL = S.ID_SUCURSAL
		WHERE LOWER(CONCAT(E.NOMBRE, ' ', S.ALIAS)) LIKE '%` + searchTermLower + `%' OR S.ID_SUCURSAL IN (
			SELECT DISTINCT PS.ID_EMPRESA
			FROM PROD_SERV AS PS
			WHERE LOWER(PS.DESCRIPCION) LIKE '%` + searchTermLower + `%'
		);
	`)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	defer rows.Close()

	var sucursales []models.Sucursal

	for rows.Next() {
		var sucursal models.Sucursal
		err := rows.Scan(&sucursal.IDSucursal, &sucursal.Alias, &sucursal.Empresa.Nombre, &sucursal.Empresa.IDEmpresa, &sucursal.Encargado.Correo, &sucursal.Encargado.ID)
		if err != nil {
			return nil, err
		}
		sucursales = append(sucursales, sucursal)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	for i, sucursal := range sucursales {
		rowsTel, err := db.Query(`
			SELECT LADA, TELEFONO
			FROM TELEFONO
			WHERE ID_PERSONA = ?;
		`, sucursal.Encargado.ID)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		defer rowsTel.Close()

		for rowsTel.Next() {

			var telefono models.Telefono

			err := rowsTel.Scan(&telefono.Lada, &telefono.Telefono)

			if err != nil {
				return nil, err
			}

			sucursales[i].Encargado.Telefonos = append(sucursales[i].Encargado.Telefonos, telefono)
		}

		if err = rowsTel.Err(); err != nil {
			return nil, err
		}
		//Obtenemos la informacion extra de la empresa
		rowsExtraInfo, err := db.Query(`
			SELECT ID_EXTRA_INFO, ID_EMPRESA,ABOUT_US
			FROM EXTRA_EMPRESA_INFO WHERE ID_EMPRESA = ?;`, sucursal.Empresa.IDEmpresa)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		defer rowsExtraInfo.Close()

		var extraInfo models.ExtraInfoEmp

		for rowsExtraInfo.Next() {
			err := rowsExtraInfo.Scan(&extraInfo.IDExtraInfoEmp, &extraInfo.IDEmpresa, &extraInfo.About)
			if err != nil {
				return nil, err
			}
		}

		if err = rowsExtraInfo.Err(); err != nil {
			return nil, err
		}

		sucursales[i].Empresa.ExtraInfo = extraInfo

		//Obtenemos los horarios de la sucursal

		rowsHorarios, err := db.Query(`
				SELECT ID_HORARIO, DIA, HORA_INICIO, HORA_FIN
				FROM HORARIOS
				WHERE ID_SUCURSAL = ?;
			`, sucursal.IDSucursal)

		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}

		defer rowsHorarios.Close()

		for rowsHorarios.Next() {
			var horario models.Horario
			err := rowsHorarios.Scan(&horario.ID, &horario.Dia, &horario.HoraInicio, &horario.HoraFin)
			if err != nil {
				return nil, err
			}
			sucursales[i].Horarios = append(sucursales[i].Horarios, horario)
		}

		if err = rowsHorarios.Err(); err != nil {
			return nil, err
		}

		//obtenemos la puntuacion de la sucursal
		rowPuntuacion := db.QueryRow(`
			SELECT IFNULL(AVG(TG.PUNTOS),0.0) AS PROMEDIO FROM TICKET_GRADES TG
			JOIN TICKET TS ON TS.ID_TICKET = TG.ID_TICKET
			WHERE TS.ID_SUCURSAL = ?;
		`, sucursal.IDSucursal)

		var puntuacion sql.NullFloat64

		err = rowPuntuacion.Scan(&puntuacion)
		if err != nil {
			fmt.Println("Error al obtener la puntuacion: ", err)
			return nil, err
		}

		if puntuacion.Valid {
			sucursales[i].Puntuacion = puntuacion.Float64
		} else {
			sucursales[i].Puntuacion = 0.0
		}
	}

	return sucursales, nil

}
