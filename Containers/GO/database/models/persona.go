package models

type PersonaToken struct {
	IDPersona int    `json:"id_persona"`
	Correo    string `json:"correo"`
}

type LoginData struct {
	Correo   string `json:"correo"`
	Password string `json:"password"`
}

//correo, password, nombres, apPaterno, apMaterno, anydesk string

type RegisterData struct {
	Correo    string `json:"correo"`
	Password  string `json:"password"`
	Nombres   string `json:"nombres"`
	ApPaterno string `json:"ap_paterno"`
	ApMaterno string `json:"ap_materno"`
	Anydesk   string `json:"anydesk"`
}

type Persona struct {
	ID         int        `json:"id_persona"`
	Correo     string     `json:"correo"`
	Nombres    string     `json:"nombres"`
	ApPaterno  string     `json:"ap_paterno"`
	ApMaterno  string     `json:"ap_materno"`
	Emp        int        `json:"emp"`
	Anydesk    string     `json:"anydesk"`
	Telefonos  []Telefono `json:"telefonos"`
	IDEmpleado int        `json:"id_empleado"`
}

type Telefono struct {
	Lada     string `json:"lada"`
	Telefono string `json:"telefono"`
}
