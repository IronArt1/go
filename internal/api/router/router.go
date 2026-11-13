package router

import (
	"database/sql"
	"net/http"
)

func MainRouter(db *sql.DB) *http.ServeMux {
	tRouter := teachersRouter(db)
	sRouter := studentsRouter()
	eRouter := execsRouter()
	bRouter := BrowserRouter()
	eRouter.Handle("/", bRouter)
	sRouter.Handle("/", eRouter)
	tRouter.Handle("/", sRouter)

	return tRouter
}
