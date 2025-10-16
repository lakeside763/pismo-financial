package model

type Transaction struct {
	TransactionID   int64   `db:"transaction_id" json:"transaction_id"`
	AccountID       int64   `db:"account_id" json:"account_id"`
	OperationTypeID int64   `db:"operation_type_id" json:"operation_type_id"`
	Amount          float64 `db:"amount" json:"amount"`
	CreatedAt       string  `db:"created_at" json:"created_at"`
}

type TransactionRequest struct {
	AccountID       int64   `json:"account_id" validate:"required,gt=0"`
	OperationTypeID int64   `json:"operation_type_id" validate:"required,gt=0"`
	Amount          float64 `json:"amount" validate:"required,ne=0"`
}