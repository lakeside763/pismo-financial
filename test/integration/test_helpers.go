package integration

import (
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/lakeside763/pismo/internal/infra/db"
)

// setupTestDB creates a test database connection for integration tests
func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	// Check for test database URL
	databaseURL := os.Getenv("DATABASE_TEST_URL")
	database, err := db.Connect(databaseURL)
	if err != nil {
		t.Skipf("Failed to connect to test database: %v. Set DATABASE_TEST_URL or ensure postgres is running.", err)
	}

	return database
}

// cleanupTestData removes test data from the database
func cleanupTestData(db *sqlx.DB, documentNumbers ...string) {
	for _, docNum := range documentNumbers {
		// Delete transactions first (due to foreign key constraint)
		db.Exec("DELETE FROM transactions WHERE account_id IN (SELECT account_id FROM accounts WHERE document_number = $1)", docNum)
		// Then delete accounts
		db.Exec("DELETE FROM accounts WHERE document_number = $1", docNum)
	}
}
