package models

/*ID_TICKET
FECHA_INICIO
FECHA_FINAL
ESTADO
ASUNTO
DETALLE*/

type TicketSoporte struct {
	IDTicket      int         `json:"id_ticket"`
	IDSucursal    int         `json:"id_sucursal"`
	FechaInicio   string      `json:"fecha_inicio"`
	FechaFinal    string      `json:"fecha_final"`
	Estado        int         `json:"estado"`
	Asunto        string      `json:"asunto"`
	Detalle       string      `json:"detalle"`
	IDPersona     int         `json:"id_persona"`
	TicketGrade   TicketGrade `json:"ticket_grade,omitempty"`
	SucursalAlias string      `json:"sucursal_alias,omitempty"`
	EmpresaNombre string      `json:"empresa_nombre,omitempty"`
}

type TicketGrade struct {
	IDGrade    int     `json:"id_grade"`
	IDPersona  int     `json:"id_persona"`
	IDTicket   int     `json:"id_ticket"`
	Puntuacion float64 `json:"puntuacion"`
	Comentario string  `json:"comentario"`
}
