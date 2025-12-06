package models

type Empresa struct {
	IDEmpresa int          `json:"id_empresa"`
	Nombre    string       `json:"nombre"`
	ExtraInfo ExtraInfoEmp `json:"extra_info,omitempty"`
}
type Sucursal struct {
	IDSucursal  int         `json:"id_sucursal"`
	Alias       string      `json:"alias"`
	Encargado   Persona     `json:"encargado"`
	Empresa     Empresa     `json:"empresa"`
	Horarios    []Horario   `json:"horarios"`
	Puntuacion  float64     `json:"puntuacion"`
	Coordenadas Coordenadas `json:"coordenadas"`
	DistanciaKm float64     `json:"distancia,omitempty"`
}
