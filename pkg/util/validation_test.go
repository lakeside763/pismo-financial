package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateDocumentNumber(t *testing.T) {
	tests := []struct {
		name           string
		documentNumber string
		expectError    bool
		errorMessage   string
	}{
		{
			name:           "Valid document number",
			documentNumber: "12345678901",
			expectError:    false,
		},
		{
			name:           "Empty document number",
			documentNumber: "",
			expectError:    true,
			errorMessage:   "document number is required",
		},
		{
			name:           "Document number with letters",
			documentNumber: "1234567890a",
			expectError:    true,
			errorMessage:   "document number must contain only digits",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDocumentNumber(tt.documentNumber)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
