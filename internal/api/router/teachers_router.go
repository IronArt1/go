package router

import (
	"database/sql"
	"log"
	"net/http"
	"restapi/internal/api/handlers"
	"restapi/internal/api/service"
	"restapi/internal/repository/sqlconnect"
)

func teachersRouter(db *sql.DB) *http.ServeMux {
	var (
		teacherRepository *sqlconnect.TeacherRepository
		teacherService    *service.TeacherService
		teacherHandler    *handlers.TeacherHandler
	)

	mux := http.NewServeMux()

	teacherRepository, err := sqlconnect.NewTeacherRepository(db)
	if err != nil {
		log.Fatalln(err)
	}
	teacherService = service.NewTeacherService(*teacherRepository)
	teacherHandler = handlers.NewTeacherHandler(*teacherService)

	mux.HandleFunc("GET /teachers", teacherHandler.GetTeachersHandler)
	mux.HandleFunc("POST /teachers", teacherHandler.AddTeacherHandler)
	mux.HandleFunc("PATCH /teachers", teacherHandler.PatchTeachersHandler)
	mux.HandleFunc("DELETE /teachers", teacherHandler.DeleteTeachersHandler)

	mux.HandleFunc("GET /teachers/{id}", teacherHandler.GetOneTeacherHandler)
	mux.HandleFunc("PUT /teachers/{id}", teacherHandler.UpdateTeacherHandler)
	mux.HandleFunc("PATCH /teachers/{id}", teacherHandler.PatchOneTeacherHandler)
	mux.HandleFunc("DELETE /teachers/{id}", teacherHandler.DeleteOneTeacherHandler)

	mux.HandleFunc("GET /teachers/{id}/students", teacherHandler.GetStudentsByTeacherId)
	mux.HandleFunc("GET /teachers/{id}/studentcount", teacherHandler.GetStudentCountByTeacherId)

	return mux

}
