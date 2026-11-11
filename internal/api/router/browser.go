package router

import (
	"net/http"
	"restapi/internal/api/handler"
)

func BrowserRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /vanila", handler.GetVanilaHandler)

	fileServer := http.FileServer(http.Dir("./assets"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	return mux
}
