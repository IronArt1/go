package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"restapi/internal/api/handlers"
	"restapi/internal/api/service"
	"restapi/internal/models"
	"restapi/internal/repository/sqlconnect"
	"testing"

	"github.com/stretchr/testify/assert"
)

type TeacherResponse struct {
	Status string
	Count  int
	Data   []models.Teacher
}

func Test_GetTeachers(t *testing.T) {
	prepareTestDatabase(t)
	is := assert.New(t)

	req, err := http.NewRequest(http.MethodGet, "/teachers", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	db, err := sqlconnect.ConnectDb()
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()
	teacherRepository, err := sqlconnect.NewTeacherRepository(db)
	if err != nil {
		fmt.Println(err)
	}
	teacherService := service.NewTeacherService(*teacherRepository)
	teacherHandler := handlers.NewTeacherHandler(*teacherService)
	handler := http.HandlerFunc(teacherHandler.GetTeachersHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	var response TeacherResponse
	err = json.NewDecoder(rr.Body).Decode(&response)
	if err != nil {
		t.Fatalf("Unable to parse JSON response: %v", err)
	}

	is.Equal("application/json", rr.Header().Get("Content-Type"))
	is.Equal("success", response.Status)
	is.Equal(2, response.Count)

	if response.Data[0].ID != 1 {
		t.Errorf("Expected user ID to be 1, got %d", response.Data[0].ID)
	}
	if response.Data[0].FirstName != "John" {
		t.Errorf("Expected name 'John', got %q", response.Data[0].FirstName)
	}

	if response.Data[1].ID != 2 {
		t.Errorf("Expected user ID to be 2, got %d", response.Data[0].ID)
	}
	if response.Data[1].FirstName != "John2" {
		t.Errorf("Expected name 'John2', got %q", response.Data[0].FirstName)
	}
}
