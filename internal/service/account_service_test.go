package service

import (
	"testing"

	"github.com/lakeside763/pismo/internal/model"
	"github.com/stretchr/testify/assert"
)

type MockAccountRepository struct {
	GetByDocumentNumberFunc func(string) (*model.Account, error)
	CreateFunc              func(string) (*model.Account, error)
	GetByIDFunc             func(int64) (*model.Account, error)
}

func (m *MockAccountRepository) GetByDocumentNumber(documentNumber string) (*model.Account, error) {
	if m.GetByDocumentNumberFunc != nil {
		return m.GetByDocumentNumberFunc(documentNumber)
	}
	return nil, nil
}

func (m *MockAccountRepository) Create(documentNumber string) (*model.Account, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(documentNumber)
	}
	return &model.Account{AccountID: 1, DocumentNumber: documentNumber}, nil // Default
}

func (m *MockAccountRepository) GetByID(accountID int64) (*model.Account, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(accountID)
	}
	return nil, nil // Default: no account found
}

func TestAccountService_CreateAccount(t *testing.T) {
	tests := []struct {
		name           string
		documentNumber string
		setupMock      func() *MockAccountRepository
		expectedError  string
		expectAccount  bool
	}{
		{
			name:           "Success - Create new account",
			documentNumber: "12345678901",
			setupMock: func() *MockAccountRepository {
				return &MockAccountRepository{
					GetByDocumentNumberFunc: func(documentNumber string) (*model.Account, error) {
						// Account doesn't exist - can create
						return nil, nil
					},
					CreateFunc: func(documentNumber string) (*model.Account, error) {
						return &model.Account{
							AccountID:      1,
							DocumentNumber: documentNumber,
						}, nil
					},
				}
			},
			expectedError: "",
			expectAccount: true,
		},
		{
			name:           "Error - Account already exists",
			documentNumber: "12345678901",
			setupMock: func() *MockAccountRepository {
				return &MockAccountRepository{
					GetByDocumentNumberFunc: func(documentNumber string) (*model.Account, error) {
						// Account already exists
						return &model.Account{
							AccountID:      1,
							DocumentNumber: documentNumber,
						}, nil
					},
				}
			},
			expectedError: "account with document number 12345678901 already exists",
			expectAccount: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := tt.setupMock()
			service := NewAccountService(mockRepo)

			// Execute
			account, err := service.CreateAccount(tt.documentNumber)

			// Assert
			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, account)
			} else {
				assert.NoError(t, err)
				if tt.expectAccount {
					assert.NotNil(t, account)
					assert.Equal(t, tt.documentNumber, account.DocumentNumber)
					assert.Equal(t, int64(1), account.AccountID)
				}
			}
		})
	}
}
