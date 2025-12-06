package models

type Comments struct {
	IDComment  int    `json:"id_comment"`
	IDPersona  int    `json:"id_persona"`
	Comentario string `json:"comentario"`
	Fecha      string `json:"fecha"`
	Nombre     int    `json:"nombre"`
	Puntuacion int    `json:"puntuacion"`
}
