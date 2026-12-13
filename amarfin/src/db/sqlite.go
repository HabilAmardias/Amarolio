package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "github.com/CovenantSQL/go-sqlite3-encrypt"
)

type Logger interface {
	Infoln(args ...interface{})
}

type DBTX interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type DBHandle struct {
	db     *sql.DB
	logger Logger
	isProd bool
}

func (cdb *DBHandle) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	if !cdb.isProd {
		cdb.logger.Infoln(query)
	}
	return cdb.db.PrepareContext(ctx, query)
}

func (cdb *DBHandle) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if !cdb.isProd {
		cdb.logger.Infoln(query)
	}
	return cdb.db.QueryContext(ctx, query, args...)
}

func (cdb *DBHandle) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if !cdb.isProd {
		cdb.logger.Infoln(query)
	}
	return cdb.db.QueryRowContext(ctx, query, args...)
}

func (cdb *DBHandle) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if !cdb.isProd {
		cdb.logger.Infoln(query)
	}
	return cdb.db.ExecContext(ctx, query, args...)
}

func (cdb *DBHandle) Close() error {
	return cdb.db.Close()
}

func (cdb *DBHandle) Begin() (*sql.Tx, error) {
	return cdb.db.Begin()
}

func wrapDB(db *sql.DB, logger Logger, isProd bool) *DBHandle {
	return &DBHandle{db, logger, isProd}
}

func ConnectDB(logger Logger, isProd bool) (*DBHandle, error) {
	dbPath := os.Getenv("AMARFIN_DB_PATH")
	if dbPath == "" {
		dbPath = "./amarfin.db"
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	key := os.Getenv("AMARFIN_DB_PASSWORD")
	if key == "" {
		return nil, errors.New("AMARFIN_DB_PASSWORD is required")
	}

	params := url.Values{}
	params.Set("_crypto_key", key)
	params.Set("_journal_mode", "WAL")
	params.Set("_busy_timeout", "5000")
	params.Set("_foreign_keys", "on")

	db, err := sql.Open("sqlite3", "file:"+dbPath+"?"+params.Encode())
	if err != nil {
		return nil, err
	}
	return wrapDB(db, logger, isProd), nil
}
