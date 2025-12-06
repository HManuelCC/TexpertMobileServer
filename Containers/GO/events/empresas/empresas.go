package empresas

import SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"

func InitEmpresasEvents() {
	SynergyNetClient.EventSlice.AddEvent("get_empresas_sucursales", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := getEmpresasSucursalesHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener sucursales: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
	SynergyNetClient.EventSlice.AddEvent("get_opiniones_sucursales", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := getOpinionesSucursalesHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener opiniones de sucursales: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("get_prodserv_by_empresa", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := getProdServByEmpresaHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al obtener productos y servicios de la empresa: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})

	SynergyNetClient.EventSlice.AddEvent("search_empresa_sucursal_by_name", func(event SynergyNetClient.Event, conn *SynergyNetClient.Client, messagePid int, destination string) {
		err := searchEmpresaSucursalByNameHandler(event.Data.(string), conn, messagePid, destination)

		if err != nil {
			var state SynergyNetClient.State = SynergyNetClient.State{}
			state.Status = false
			state.Message = "Error al buscar empresa o sucursal por nombre: " + err.Error()
			state.Error = err.Error()
			state.SendData(conn, messagePid, destination)
		}
	})
}
