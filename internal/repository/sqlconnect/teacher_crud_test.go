package sqlconnect

import (
	"errors"
	"net/http/httptest"
	"restapi/internal/models"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func teacherColumns() []string {
	return []string{
		"id",
		"first_name",
		"last_name",
		"email",
		"class",
		"subject",
	}
}

func TestGetTeachersDBHandler_Success(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows(teacherColumns()).
		AddRow(1, "Alex", "Green", "alex_green@gmail.com", "10A", "Mathematics").
		AddRow(2, "Peter", "Gerber", "peter_gerber@gmail.ru", "4B", "Biology")

	baseSQL := "SELECT id, first_name, last_name, email, class, subject FROM teachers WHERE 1=1"
	mock.ExpectQuery(baseSQL).WillReturnRows(rows)

	r := httptest.NewRequest("GET", "/teachers", nil)
	tr, err := NewTeacherRepository(db)
	require.NoError(t, err)

	var teachers []models.Teacher
	teachers, err = tr.GetTeachersDbHandler(teachers, r)

	require.NoError(t, err)
	require.Len(t, teachers, 2)
	assert.Equal(t, 1, teachers[0].ID)
	assert.Equal(t, "Alex", teachers[0].FirstName)
	assert.Equal(t, "Biology", teachers[1].Subject)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTeachersDBHandler_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .* FROM teachers WHERE 1=1`).
		WillReturnRows(sqlmock.NewRows(teacherColumns()))

	r := httptest.NewRequest("GET", "/teachers", nil)
	tr, err := NewTeacherRepository(db)
	require.NoError(t, err)

	teachers := []models.Teacher{}
	teachers, err = tr.GetTeachersDbHandler(teachers, r)

	require.NoError(t, err)
	assert.NotNil(t, teachers)
	assert.Len(t, teachers, 0)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTeachersDBHandler_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT .* FROM teachers WHERE 1=1`).
		WillReturnError(errors.New("db down"))

	r := httptest.NewRequest("GET", "/teachers", nil)
	tr, err := NewTeacherRepository(db)
	require.NoError(t, err)

	var teachers []models.Teacher
	teachers, err = tr.GetTeachersDbHandler(teachers, r)

	require.Error(t, err)
	assert.Nil(t, teachers)
	assert.Equal(t, "error retrieving data", err.Error())
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTeachersDBHandler_ScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows(teacherColumns()).
		AddRow("not-an-int", 10, 20, 30, 40, 50)

	mock.ExpectQuery(`SELECT .* FROM teachers WHERE 1=1`).WillReturnRows(rows)

	r := httptest.NewRequest("GET", "/teachers", nil)
	tr, err := NewTeacherRepository(db)
	require.NoError(t, err)

	var teachers []models.Teacher
	teachers, err = tr.GetTeachersDbHandler(teachers, r)

	require.Error(t, err)
	assert.Nil(t, teachers)
	assert.Equal(t, "error retrieving data", err.Error())
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTeachersDBHandler_RowsErr(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows(teacherColumns()).
		AddRow(1, 10, 20, 30, 40, 50).
		RowError(0, errors.New("iteration boom"))

	mock.ExpectQuery(`SELECT .* FROM teachers WHERE 1=1`).WillReturnRows(rows)

	r := httptest.NewRequest("GET", "/teachers", nil)
	tr, err := NewTeacherRepository(db)
	require.NoError(t, err)

	var teachers []models.Teacher
	_, err = tr.GetTeachersDbHandler(teachers, r)

	require.Error(t, err)
	assert.Equal(t, "error retrieving data", err.Error())
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTeachersDBHandler_WithFilterAndOrder(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	defer db.Close()

	expectedSQL := `SELECT id, first_name, last_name, email, class, subject FROM teachers WHERE 1=1 AND first_name = ? ORDER BY first_name asc`

	rows := sqlmock.NewRows(teacherColumns()).
		AddRow(1, 10, 20, 30, 40, 50)

	mock.ExpectQuery(expectedSQL).
		WithArgs("10").
		WillReturnRows(rows)

	r := httptest.NewRequest("GET", "/teachers?first_name=10&orderBy=first_name:asc", nil)
	tr, err := NewTeacherRepository(db)
	require.NoError(t, err)

	var teachers []models.Teacher
	teachers, err = tr.GetTeachersDbHandler(teachers, r)

	require.NoError(t, err)
	assert.Len(t, teachers, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}
