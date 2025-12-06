package database

import (
	"database/sql"
	"go_containers/database/models"
)

func LoginUser(correo, password string) (personaTokenData *models.PersonaToken, errorMsg string, err error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, "", err
	}
	defer db.Close()

	_, err = db.Exec(`SET @p_error = NULL`)
	if err != nil {
		return nil, "", err
	}

	_, err = db.Exec(`SET @p_id_persona = NULL`)
	if err != nil {
		return nil, "", err
	}

	_, err = db.Exec(`SET @p_correo_persona = NULL`)
	if err != nil {
		return nil, "", err
	}

	// Llamada al procedimiento
	_, err = db.Exec(`
		CALL TEXPERT.LOGIN_USER(?, ?, @p_error, @p_id_persona, @p_correo_persona);
	`, correo, password)
	if err != nil {
		return nil, "", err
	}
	var errorSql, correoSql sql.NullString
	var id sql.NullInt64
	// Leer valores OUT
	row := db.QueryRow(`SELECT @p_error, @p_id_persona, @p_correo_persona;`)
	err = row.Scan(&errorSql, &id, &correoSql)
	if err != nil {
		return nil, "", err
	}
	var personaData models.PersonaToken = models.PersonaToken{}
	if errorSql.Valid {
		errorMsg = errorSql.String
	}
	if id.Valid {
		personaData.IDPersona = int(id.Int64)
	}

	if correoSql.Valid {
		personaData.Correo = correoSql.String
	}

	if personaData.IDPersona != 0 {
		return &personaData, "", nil
	}

	return nil, errorMsg, nil
}

func RegisterUser(correo, password, nombres, apPaterno, apMaterno, anydesk string) (personaTokenData *models.PersonaToken, errorMsg string, err error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, "", err
	}
	defer db.Close()

	_, err = db.Exec(`SET @p_error = NULL`)
	if err != nil {
		return nil, "", err
	}

	_, err = db.Exec(`SET @p_id_persona = NULL`)
	if err != nil {
		return nil, "", err
	}

	_, err = db.Exec(`
		CALL TEXPERT.REGISTER_USER(?, ?, ?, ?, ?, ?, @p_error, @p_id_persona);
	`, correo, password, nombres, apPaterno, apMaterno, anydesk)
	if err != nil {
		return nil, "", err
	}

	var errorMsgSql sql.NullString
	var idPersonaSql sql.NullInt64

	// Leer valores OUT
	row := db.QueryRow(`SELECT @p_error, @p_id_persona;`)
	err = row.Scan(&errorMsgSql, &idPersonaSql)
	if err != nil {
		return nil, "", err
	}

	if errorMsgSql.Valid {
		errorMsg = errorMsgSql.String
	}

	if idPersonaSql.Valid {
		personaTokenData.IDPersona = int(idPersonaSql.Int64)
	}

	if personaTokenData.IDPersona != 0 {
		// Si todo salio bien, buscamos el correo para retornarlo
		row := db.QueryRow(`SELECT CORREO FROM PERSONA WHERE ID_PERSONA = ?;`, personaTokenData.IDPersona)
		var correo sql.NullString
		err = row.Scan(&correo)
		if err != nil {
			return nil, "", err
		}
		if correo.Valid {
			personaTokenData.Correo = correo.String
		}
		return personaTokenData, "", nil
	}

	return nil, errorMsg, nil
}
