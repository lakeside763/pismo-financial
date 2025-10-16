package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/lakeside763/pismo/internal/model"
	"github.com/lakeside763/pismo/pkg/util"
)

type AccountRepository interface {
	Create(documentNumber string) (*model.Account, error)
	GetByID(accountID int64) (*model.Account, error)
	GetByDocumentNumber(documentNumber string) (*model.Account, error)
}

type accountRepository struct {
	db *sqlx.DB
}

func NewAccountRepository(db *sqlx.DB) AccountRepository {
	return &accountRepository{db: db}
}

// Create implements AccountRepository.
func (r *accountRepository) Create(documentNumber string) (*model.Account, error) {
	var acc model.Account
	query := `
		INSERT INTO accounts (document_number) 
		VALUES ($1) 
		RETURNING account_id, document_number, created_at, updated_at
	`

	if err := r.db.Get(&acc, query, documentNumber); err != nil {
		return nil, err
	}
	return &acc, nil
}

// GetByID implements AccountRepository.
func (r *accountRepository) GetByID(accountID int64) (*model.Account, error) {
	var acc model.Account
	query := `
		SELECT account_id, document_number, created_at, updated_at 
		FROM accounts 
		WHERE account_id = $1
	`
	err := r.db.Get(&acc, query, accountID)
	if err != nil {
		return nil, util.ErrNoRows(err)
	}
	return &acc, nil
}

func (r *accountRepository) GetByDocumentNumber(documentNumber string) (*model.Account, error) {
	var acc model.Account
	query := `
		SELECT account_id, document_number, created_at, updated_at 
		FROM accounts 
		WHERE document_number = $1
	`
	err := r.db.Get(&acc, query, documentNumber)
	if err != nil {
		return nil, util.ErrNoRows(err) // Return actual database errors
	}
	return &acc, nil
}
