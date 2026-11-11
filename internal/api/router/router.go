package router

import (
	"net/http"
)

func MainRouter() *http.ServeMux {
	tRouter := teachersRouter()
	sRouter := studentsRouter()
	bRouter := BrowserRouter()
	sRouter.Handle("/", execsRouter())
	sRouter.Handle("/", bRouter)
	tRouter.Handle("/", sRouter)

	return tRouter
}
