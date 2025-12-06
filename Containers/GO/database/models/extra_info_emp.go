package models

type ExtraInfoEmp struct {
	IDExtraInfoEmp int    `json:"id_extra_info_emp"`
	IDEmpresa      int    `json:"id_empresa"`
	About          string `json:"about"`
}
