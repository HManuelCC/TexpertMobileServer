package empresas

import (
	"encoding/json"
	"fmt"
	"go_containers/database"
	"go_containers/database/models"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
)

func getEmpresasSucursalesHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var userCords models.UserCords

	err := json.Unmarshal([]byte(data), &userCords)
	if err != nil {
		return err
	}

	var state SynergyNetClient.State = SynergyNetClient.State{}

	empresasSucursales, err := database.GetEmpresasSucursales(userCords)
	if err != nil {
		fmt.Println(err)
		return err
	}

	state.Status = true
	state.Message = "Empresas y sucursales obtenidas correctamente"
	state.Data = empresasSucursales
	state.SendData(conn, messagePid, destination)

	return nil
}

func getOpinionesSucursalesHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var estado SynergyNetClient.State = SynergyNetClient.State{}

	var sucursalID struct {
		IDSucursal int `json:"id_sucursal"`
	}

	fmt.Println("getOpinionesSucursalesHandler called with data:", data)

	err := json.Unmarshal([]byte(data), &sucursalID)
	if err != nil {
		fmt.Println("Error al parsear datos de entrada:", err)
		return err
	}

	opiniones, err := database.GetSucursaleOpiniones(sucursalID.IDSucursal)
	if err != nil {

		fmt.Println("Error al obtener opiniones de la sucursal:", err)
		return err
	}

	jsondata, _ := json.Marshal(opiniones)
	fmt.Println("Opiniones obtenidas:", string(jsondata))

	estado.Status = true
	estado.Message = "Opiniones obtenidas correctamente"
	estado.Data = opiniones
	estado.SendData(conn, messagePid, destination)

	return nil
}

func getProdServByEmpresaHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var estado SynergyNetClient.State = SynergyNetClient.State{}

	var empresaID struct {
		IDEmpresa int `json:"id_empresa"`
	}

	err := json.Unmarshal([]byte(data), &empresaID)
	if err != nil {
		return err
	}

	prodServs, err := database.GetEmpresaProdServs(empresaID.IDEmpresa)
	if err != nil {
		return err
	}

	estado.Status = true
	estado.Message = "Productos y servicios obtenidos correctamente"
	estado.Data = prodServs
	estado.SendData(conn, messagePid, destination)

	return nil
}

func searchEmpresaSucursalByNameHandler(data string, conn *SynergyNetClient.Client, messagePid int, destination string) error {
	var estado SynergyNetClient.State = SynergyNetClient.State{}

	var searchData struct {
		SearchTerm string `json:"query"`
	}

	err := json.Unmarshal([]byte(data), &searchData)
	if err != nil {
		return err
	}
	results, err := database.SearchEmpresaSucursalByName(searchData.SearchTerm)
	if err != nil {
		fmt.Println("Error al buscar empresa o sucursal por nombre:", err)
		return err
	}

	estado.Status = true
	estado.Message = "Búsqueda realizada correctamente"
	estado.Data = results
	estado.SendData(conn, messagePid, destination)

	return nil
}
