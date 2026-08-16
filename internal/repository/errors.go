package repository

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("resource not found")

func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, ErrNotFound)
}
