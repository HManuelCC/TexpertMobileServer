package models

type Coordenadas struct {
	IDCoordenadas int     `json:"id_coordenadas"`
	Latitud       float64 `json:"latitud"`
	Longitud      float64 `json:"longitud"`
}
