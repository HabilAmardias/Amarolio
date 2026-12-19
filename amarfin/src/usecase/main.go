package usecase

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
)

func WithTransaction(db *db.DBHandle, f func(tx db.DBTX) error) error {
	tx, err := db.Begin()
	if err != nil {
		return customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	defer tx.Rollback()

	if err := f(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return nil
}
