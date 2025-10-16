package util

import (
	"database/sql"
	"errors"
)

func ErrNoRows(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}