package service

import (
	"net/http"
	"restapi/internal/models"
	"restapi/internal/repository/sqlconnect"
)

type TService interface {
	GetTeachers(teachers []models.Teacher, r *http.Request) ([]models.Teacher, error)
	GetTeacherByID(id int) (models.Teacher, error)
	AddTeachers(newTeachers []models.Teacher) ([]models.Teacher, error)
	UpdateTeacher(id int, updatedTeacher models.Teacher) (models.Teacher, error)
	PatchTeachers(updates []map[string]interface{}) error
	PatchOneTeacher(id int, updates map[string]interface{}) (models.Teacher, error)
	DeleteOneTeacher(id int) error
	DeleteTeachers(ids []int) ([]int, error)
	GetStudentsByTeacherIdFromDb(teacherId string, students []models.Student) ([]models.Student, error)
	GetStudentCountByTeacherIdFromDb(teacherId string) (int, error)
}

type TeacherService struct {
	TeacherRepository sqlconnect.TeacherRepository
}

func NewTeacherService(teacherRepository sqlconnect.TeacherRepository) *TeacherService {
	return &TeacherService{
		TeacherRepository: teacherRepository,
	}
}

func (ts *TeacherService) GetTeachers(teachers []models.Teacher, r *http.Request) ([]models.Teacher, error) {
	return ts.TeacherRepository.GetTeachersDbHandler(teachers, r)
}

func (ts *TeacherService) GetTeacherById(id int) (models.Teacher, error) {
	return ts.TeacherRepository.GetTeacherByID(id)
}

func (ts *TeacherService) AddTeachersDBHandler(newTeachers []models.Teacher) ([]models.Teacher, error) {
	return ts.TeacherRepository.AddTeachersDBHandler(newTeachers)
}

func (ts *TeacherService) UpdateTeacher(id int, updatedTeacher models.Teacher) (models.Teacher, error) {
	return ts.TeacherRepository.UpdateTeacher(id, updatedTeacher)
}

func (ts *TeacherService) PatchTeachers(updates []map[string]interface{}) error {
	return ts.TeacherRepository.PatchTeachers(updates)
}

func (ts *TeacherService) PatchOneTeacher(id int, updates map[string]interface{}) (models.Teacher, error) {
	return ts.TeacherRepository.PatchOneTeacher(id, updates)
}

func (ts *TeacherService) DeleteOneTeacher(id int) error {
	return ts.TeacherRepository.DeleteOneTeacher(id)
}

func (ts *TeacherService) DeleteTeachers(ids []int) ([]int, error) {
	return ts.TeacherRepository.DeleteTeachers(ids)
}

func (ts *TeacherService) GetStudentsByTeacherIdFromDb(teacherId string, students []models.Student) ([]models.Student, error) {
	return ts.TeacherRepository.GetStudentsByTeacherIdFromDb(teacherId, students)
}

func (ts *TeacherService) GetStudentCountByTeacherIdFromDb(teacherId string) (int, error) {
	return ts.TeacherRepository.GetStudentCountByTeacherIdFromDb(teacherId)
}
