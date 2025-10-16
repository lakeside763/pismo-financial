package model

type OperationType struct {
	OperationTypeID int64  `db:"operation_type_id" json:"operation_type_id"`
	Type            string `db:"type" json:"type"` // e.g., "debit" or "credit"
	Description     string `db:"description" json:"description"`
	CreatedAt       string `db:"created_at" json:"created_at"`
	UpdatedAt       string `db:"updated_at" json:"updated_at"`
}
