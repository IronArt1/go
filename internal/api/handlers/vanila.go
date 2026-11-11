package handlers

import (
	"html/template"
	"net/http"
	"restapi/cmd/api/assets"
)

func GetVanilaHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(assets.TemplateFS, "vanila_js.html")
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err = tmpl.Execute(w, []string{})
	if err != nil {
		panic(err)
	}
}
