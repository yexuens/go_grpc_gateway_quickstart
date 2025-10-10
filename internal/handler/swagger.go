package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"

	scalargo "github.com/bdpiprava/scalar-go"
)

func ServeSwagger(w http.ResponseWriter, r *http.Request) {

	const swaggerFile = "proto/docs/learn_grpc.swagger.json"

	if _, err := os.Stat(swaggerFile); os.IsNotExist(err) {
		http.Error(w, "Swagger file not found. Did you run protoc?", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	file, err := os.Open(swaggerFile)
	if err != nil {
		http.Error(w, "Failed to open swagger file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	io.Copy(w, file)
}

func ServeDocs(w http.ResponseWriter, r *http.Request) {
	html, err := scalargo.NewV2(
		scalargo.WithSpecURL("/swagger.json"),
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	_, err = fmt.Fprint(w, html)
	if err != nil {
		return
	}
}

func RegisterSwaggerHandler(httpMux *http.ServeMux) {
	httpMux.HandleFunc("/swagger.json", ServeSwagger)
	httpMux.HandleFunc("/docs", ServeDocs)
}
