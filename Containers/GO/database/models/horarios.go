package models

type Horario struct {
	ID         int    `json:"id_horario"`
	Dia        string `json:"dia"`
	HoraInicio string `json:"apertura"`
	HoraFin    string `json:"cierre"`
}
