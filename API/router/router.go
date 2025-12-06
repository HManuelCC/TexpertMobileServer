package router

import (
	"net/http"

	"supportmobileserver/handlers"
	"supportmobileserver/router/midelware"

	SynergyNetClient "github.com/HManuelCC/SynergyNetClient/v2/Socket_client"
	"github.com/gorilla/mux"
)

func CreateRouterAuth(conn *SynergyNetClient.Client, auth *midelware.JWTAuth) *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/texpert/user/login", func(w http.ResponseWriter, r *http.Request) {
		handlers.LoginHandler(w, r, conn)
	}).Methods("POST")
	router.HandleFunc("/texpert/user/register", func(w http.ResponseWriter, r *http.Request) {
		handlers.RegisterHandler(w, r, conn)
	}).Methods("POST")
	router.HandleFunc("/api/user/refresh-token", func(w http.ResponseWriter, r *http.Request) {
		handlers.RefreshTokenHandler(w, r, conn)
	}).Methods("POST")
	/*router.HandleFunc("/texpert/empresas/sucursales", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetEmpresasSucursalesHandler(w, r, conn)
	}).Methods("POST")*/

	return router

}

func CreateProtectedRouter(conn *SynergyNetClient.Client, auth *midelware.JWTAuth, router *mux.Router) {

	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(auth.Middleware)

	protected.HandleFunc("/texpert/user/profile", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetPersonaHandler(w, r, conn)
	}).Methods("GET")

	CreateRouterEmpresas(conn, auth, protected)
	CreateRouterTickets(conn, auth, protected)

}

func CreateRouterEmpresas(conn *SynergyNetClient.Client, auth *midelware.JWTAuth, router *mux.Router) {

	router.HandleFunc("/texpert/empresas/sucursales", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetEmpresasSucursalesHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/sucursales/opiniones", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetOpinionesSucursalesHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/empresas/prodserv", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetProdServByEmpresaHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/empresas/sucursales/search", func(w http.ResponseWriter, r *http.Request) {
		handlers.SearchEmpresaSucursalByNameHandler(w, r, conn)
	}).Methods("POST")

}

func CreateRouterTickets(conn *SynergyNetClient.Client, auth *midelware.JWTAuth, router *mux.Router) {

	// Define ticket-related routes here

	router.HandleFunc("/texpert/tickets/nuevo", func(w http.ResponseWriter, r *http.Request) {
		handlers.CreateTicketHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/tickets/persona", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetTicketsByPersonaHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/tickets/empleado", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetTicketsEmployeeHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/tickets/empleado/tomar", func(w http.ResponseWriter, r *http.Request) {
		handlers.TakeTicketByEmployeeHandler(w, r, conn)
	}).Methods("POST")

	router.HandleFunc("/texpert/tickets/mensajes/obtener", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetMessagesByTicketHandler(w, r, conn)
	}).Methods("POST")

}
