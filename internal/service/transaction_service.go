package service

import (
	"fmt"
	"strings"

	"github.com/lakeside763/pismo/internal/model"
	"github.com/lakeside763/pismo/internal/repository"
)

type TransactionService struct {
	repo repository.TransactionRepository
}

func NewTransactionService(repo repository.TransactionRepository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) CreateTransaction(req *model.TransactionRequest) (*model.Transaction, error) {
	exists, err := s.repo.AccountExists(req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to check account existence: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("account with ID %d does not exist", req.AccountID)
	}

	op, err := s.repo.GetOperationTypeByID(req.OperationTypeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get operation type: %w", err)
	}
	
	// Clean the type value and normalize
	opType := strings.ToLower(strings.TrimSpace(op.Type))

	// Apply sign rule based on operation type
	if opType != "debit" && opType != "credit" {
		return nil, fmt.Errorf("invalid operation type: %s", opType)
	}
	if opType == "debit" {
		req.Amount = -req.Amount
	}

	tx, err := s.repo.Create(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}
	return tx, nil
}
