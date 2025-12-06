package database

import "go_containers/database/models"

func GetEmpresaProdServs(idEmpresa int) ([]models.ProdServ, error) {
	db, err := connectToMySQL()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT ID, TIPO, DESCRIPCION, PRECIO, ID_EMPRESA
		FROM PROD_SERV
		WHERE ID_EMPRESA = ?;
	`, idEmpresa)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var prodServs []models.ProdServ = []models.ProdServ{}

	for rows.Next() {

		var prodServ models.ProdServ

		err := rows.Scan(&prodServ.IDProdServ, &prodServ.Tipo, &prodServ.Descripcion, &prodServ.Precio, &prodServ.IDEmpresa)

		if err != nil {
			return nil, err
		}

		prodServs = append(prodServs, prodServ)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return prodServs, nil
}
