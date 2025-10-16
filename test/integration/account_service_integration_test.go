package integration

import (
	"testing"

	"github.com/lakeside763/pismo/internal/repository"
	"github.com/lakeside763/pismo/internal/service"
	"github.com/stretchr/testify/assert"
)

// TestAccountServiceIntegration_CreateAccount tests the CreateAccount method with a real database
func TestAccountServiceIntegration_CreateAccount(t *testing.T) {
	// Setup: Connect to test database
	database := setupTestDB(t)
	defer database.Close()

	// Setup: Create repositories and service
	accountRepo := repository.NewAccountRepository(database)
	accountService := service.NewAccountService(accountRepo)

	// Test data
	documentNumber := "98765432101"

	// Cleanup: Remove test data before and after test
	cleanupTestData(database, documentNumber)
	t.Cleanup(func() {
		cleanupTestData(database, documentNumber)
	})

	// Test 1: Successfully create a new account
	t.Run("Success - Create new account", func(t *testing.T) {
		account, err := accountService.CreateAccount(documentNumber)

		assert.NoError(t, err)
		assert.NotNil(t, account)
		assert.Equal(t, documentNumber, account.DocumentNumber)
		assert.Greater(t, account.AccountID, int64(0))
	})

	// Test 2: Try to create the same account again (should fail)
	t.Run("Error - Account already exists", func(t *testing.T) {
		account, err := accountService.CreateAccount(documentNumber)

		assert.Error(t, err)
		assert.Nil(t, account)
		assert.Contains(t, err.Error(), "already exists")
	})
}
