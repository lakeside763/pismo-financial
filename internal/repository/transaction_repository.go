package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/lakeside763/pismo/internal/model"
	"github.com/lakeside763/pismo/pkg/util"
)

type TransactionRepository interface {
	Create(req *model.TransactionRequest) (*model.Transaction, error)
	AccountExists(accountID int64) (bool, error)
	GetOperationTypeByID(operationTypeID int64) (*model.OperationType, error)
}

type transactionRepository struct {
	db *sqlx.DB
}

func NewTransactionRepository(db *sqlx.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

// AccountExists implements TransactionRepository.
func (t *transactionRepository) AccountExists(accountID int64) (bool, error) {
	var exists bool
	query := `SELECT true FROM accounts WHERE account_id = $1`
	err := t.db.Get(&exists, query, accountID)
	if err != nil {
		return false, util.ErrNoRows(err)
	}
	return true, nil
}

// Create implements TransactionRepository.
func (t *transactionRepository) Create(req *model.TransactionRequest) (*model.Transaction, error) {
	var tx model.Transaction
	query := `
		INSERT INTO transactions (account_id, operation_type_id, amount)
		VALUES ($1, $2, $3)
		RETURNING transaction_id, account_id, operation_type_id, amount, created_at
	`
	amount := util.AmountToCents(req.Amount)
	err := t.db.Get(&tx, query, req.AccountID, req.OperationTypeID, amount)
	if err != nil {
		return nil, err
	}
	
	tx.Amount = util.CentsToAmount(amount)
	return &tx, nil
}

// GetOperationTypeByID implements TransactionRepository.
func (t *transactionRepository) GetOperationTypeByID(operationTypeID int64) (*model.OperationType, error) {
	var op model.OperationType
	query := `
		SELECT operation_type_id, description, type
		FROM operation_types
		WHERE operation_type_id = $1
	`
	err := t.db.Get(&op, query, operationTypeID)
	if err != nil {
		return nil, util.ErrNoRows(err)
	}
	return &op, nil
}
