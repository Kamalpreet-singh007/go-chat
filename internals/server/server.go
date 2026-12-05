package server

import (
	"net/http"
)

func StartServer(mux *http.ServeMux) {

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	srv.ListenAndServe()

}
