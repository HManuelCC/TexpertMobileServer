package models

type Direccion struct {
	IDDireccion int    `json:"id_direccion"`
	Street      string `json:"calle"`
	City        string `json:"municipio"`
	State       string `json:"estado"`
	Country     string `json:"pais"`
	PostalCode  string `json:"codigo_postal"`
}
