package util

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/lakeside763/pismo/internal/model"
)

// ValidateDocumentNumber validates that document number meets the requirements
func ValidateDocumentNumber(documentNumber string) error {
	// Remove any whitespace
	documentNumber = strings.TrimSpace(documentNumber)

	// Check if empty
	if documentNumber == "" {
		return fmt.Errorf("document number is required")
	}

	// Check if it contains only digits
	if !regexp.MustCompile(`^\d+$`).MatchString(documentNumber) {
		return fmt.Errorf("document number must contain only digits")
	}

	// Check if it's not more than 11 digits
	if len(documentNumber) != 11 {
		return fmt.Errorf("document number must be exactly 11 digits")
	}

	return nil
}



// ParseAndValidateAccountID parses string to int64 and validates it
func ParseAndValidateAccountID(accountIDStr string) (int64, error) {
	// Remove any whitespace
	accountIDStr = strings.TrimSpace(accountIDStr)

	// Check if empty
	if accountIDStr == "" {
		return 0, fmt.Errorf("account ID is required")
	}

	// Parse string to int64
	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("account ID must be a valid number")
	}

	return accountID, nil
}

func ValidateTransactionRequest(req *model.TransactionRequest) error {
	if req.AccountID <= 0 {
		return fmt.Errorf("account ID must be a positive number, got: %d", req.AccountID)
	}

	if req.OperationTypeID <= 0 {
		return fmt.Errorf("operation type ID must be a positive number, got: %d", req.OperationTypeID)
	}

	if req.Amount <= 0 {
		return fmt.Errorf("amount must be a positive number, got: %.2f", req.Amount)
	}

	return nil
}
