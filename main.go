package main

import (
	"net/http"
)

func main() {
	serverMux := http.NewServeMux()
	serverStruct := http.Server{
		Handler: serverMux,
		Addr:    "8080",
	}
	serverStruct.ListenAndServe()
}
