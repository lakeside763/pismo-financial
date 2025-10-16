package service

import (
	"fmt"

	"github.com/lakeside763/pismo/internal/model"
	"github.com/lakeside763/pismo/internal/repository"
)

type AccountService struct {
	repo repository.AccountRepository
}

func NewAccountService(repo repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(documentNumber string) (*model.Account, error) {
	existingAccount, err := s.repo.GetByDocumentNumber(documentNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing account: %w", err)
	}

	if existingAccount != nil {
		return nil, fmt.Errorf("account with document number %s already exists", documentNumber)
	}

	return s.repo.Create(documentNumber)
}

func (s *AccountService) GetAccount(accountID int64) (*model.Account, error) {
	existingAccount, err := s.repo.GetByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve account: %w", err)
	}
	if existingAccount == nil {
		return nil, fmt.Errorf("account with ID %d not found", accountID)
	}
	return existingAccount, nil
}
