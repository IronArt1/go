package router

import (
	"net/http"
	"restapi/internal/api/handlers"
)

func BrowserRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /vanila", handlers.GetVanilaHandler)

	fileServer := http.FileServer(http.Dir("./assets"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	return mux
}
