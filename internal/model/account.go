package model

type Account struct {
	AccountID     int64  `db:"account_id" json:"account_id"`
	DocumentNumber string `db:"document_number" json:"document_number"`
	CreatedAt     string `db:"created_at" json:"created_at"`
	UpdatedAt     string `db:"updated_at" json:"updated_at"`
}

type AccountRequest struct {
	DocumentNumber string `json:"document_number" validate:"required,len=11,numeric"`
}

type AccountResponse struct {
	AccountID     int64  `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}
