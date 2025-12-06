package models

type ProdServ struct {
	IDProdServ  int     `json:"id_prod_serv"`
	Tipo        string  `json:"tipo"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	IDEmpresa   int     `json:"id_empresa"`
}
