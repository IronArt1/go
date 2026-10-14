package integration

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"restapi/internal/repository/sqlconnect"
	"runtime"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-testfixtures/testfixtures/v3"
	"github.com/joho/godotenv"
)

var (
	db       *sql.DB
	fixtures *testfixtures.Loader
)

func TestMain(m *testing.M) {
	var err error

	_, b, _, _ := runtime.Caller(0)
	basePath := filepath.Dir(b)
	envPath := filepath.Join(basePath, "../cmd/api/.env.test")
	err = godotenv.Load(envPath)
	if err != nil {
		log.Fatalf("Error loading %s file: %v", envPath, err)
	}

	db, err = sqlconnect.ConnectDb()
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}

	fixtures, err = testfixtures.New(
		testfixtures.Database(db),
		testfixtures.Dialect("mysql"),
		testfixtures.Directory("testdata/fixtures"), // Folder containing your YAML files
	)
	if err != nil {
		log.Fatalf("Failed to initialize fixtures: %v", err)
	}

	os.Exit(m.Run())
}

func prepareTestDatabase(t *testing.T) {
	t.Helper()
	if err := fixtures.Load(); err != nil {
		t.Fatalf("Failed to load fixtures: %v", err)
	}
}
