/*final String id;
  final String companyName;
  final String subject;
  final DateTime creationDate;
  final TicketStatus status;
  final String? customerName;
  final String? lastMessageSnippet;
  final MessageSender? lastMessageSender;*/

package models

type TicketEmpleadoSoporte struct {
	ID              int    `json:"id_ticket_empleado_soporte"`
	EmpresaNombre   string `json:"empresa_nombre"`
	Asunto          string `json:"asunto"`
	FechaCreacion   string `json:"fecha_creacion"`
	Estado          int    `json:"estado"`
	ClienteNombre   string `json:"cliente_nombre"`
	UltimoMensaje   string `json:"ultimo_mensaje"`
	RemitenteUltimo int    `json:"remitente_ultimo"`
}
