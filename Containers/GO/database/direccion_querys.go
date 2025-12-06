package database

func GetSucursalDireccion(idSucursal int) (direccion string, err error) {
	db, err := connectToMySQL()
	if err != nil {
		return "", err
	}
	defer db.Close()

	row := db.QueryRow(`
		SELECT CONCAT(CALLE, ' ', NUM_EXTERIOR, ' ', NUM_INTERIOR, ' ', COLONIA, ' ', CIUDAD, ' ', ESTADO, ' ', CODIGO_POSTAL)
		FROM DIRECCION
		WHERE ID_DIRECCION = (
			SELECT ID_DIRECCION
			FROM SUCURSAL
			WHERE ID_SUCURSAL = ?
		);
	`, idSucursal)

	err = row.Scan(&direccion)
	if err != nil {
		return "", err
	}

	return direccion, nil
}
