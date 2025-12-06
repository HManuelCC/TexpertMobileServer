package database

import "go_containers/database/models"

func GetSucursaleOpiniones(idSucursal int) ([]models.Comments, error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT OS.ID_COMENT, OS.COMENTARIO, OS.FECHA, OS.ID_PERSONA, P.NOMBRES
		FROM COMENTS AS OS
		JOIN PERSONA AS P ON P.ID_PERSONA = OS.ID_PERSONA
		WHERE OS.ID_SUCURSAL = ?;
	`, idSucursal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var opiniones []models.Comments = []models.Comments{}

	for rows.Next() {
		var opinion models.Comments
		err := rows.Scan(&opinion.IDComment, &opinion.Comentario, &opinion.Fecha, &opinion.IDPersona, &opinion.Nombre)
		if err != nil {
			return nil, err
		}
		opiniones = append(opiniones, opinion)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	//optenemos el avg de cada comentario en base a los tickets del usuario
	for i, opin := range opiniones {
		row := db.QueryRow(`
			SELECT IFNULL(FLOOR(AVG(TG.PUNTUACION)), 0) 
			FROM TICKET_has_PERSONA TP
			JOIN TICKET_GRADES TG ON TG.ID_TICKET = TP.ID_TICKET
			WHERE TG.ID_PERSONA = ?;
		`, opin.IDPersona)

		var avgPuntuacion float64
		err := row.Scan(&avgPuntuacion)
		if err != nil {
			return nil, err
		}
		opiniones[i].Puntuacion = int(avgPuntuacion)
	}

	return opiniones, nil
}
