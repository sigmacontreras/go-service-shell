package main

import (
	"net/http"

	"github.com/sigmacontreras/go-service-shell/internal/registry"
	"github.com/sigmacontreras/go-service-shell/pkg/database"
)

func main() {
	database.InitDatabase()
	defer database.CloseDatabase()

	router := http.NewServeMux()

	reg := registry.Registered()
	router.HandleFunc("GET /api/v1/{name}", reg.Handle)

	server := http.Server{
		Addr:    ":4202",
		Handler: router,
	}
	server.ListenAndServe()
}
