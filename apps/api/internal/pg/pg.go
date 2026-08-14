// Package pg owns connection pools and transaction scope.
//
// Reads and writes are routed explicitly. Read returns a replica-backed querier;
// every write goes through Write, which opens a transaction. Writer access is
// therefore opt-in and visible in review — which matters before the replica
// exists, because admin tooling is written against Read from day one.
package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

type DB struct {
	reader *pgxpool.Pool
	writer *pgxpool.Pool
}

func Open(ctx context.Context, writerURL, readerURL string) (*DB, error) {
	writer, err := pgxpool.New(ctx, writerURL)
	if err != nil {
		return nil, fmt.Errorf("open writer pool: %w", err)
	}
	if err := writer.Ping(ctx); err != nil {
		writer.Close()
		return nil, fmt.Errorf("ping writer: %w", err)
	}

	if readerURL == writerURL {
		return &DB{reader: writer, writer: writer}, nil
	}

	reader, err := pgxpool.New(ctx, readerURL)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("open reader pool: %w", err)
	}
	if err := reader.Ping(ctx); err != nil {
		reader.Close()
		writer.Close()
		return nil, fmt.Errorf("ping reader: %w", err)
	}
	return &DB{reader: reader, writer: writer}, nil
}

func (db *DB) Close() {
	if db.reader != db.writer {
		db.reader.Close()
	}
	db.writer.Close()
}

// Read is the replica-backed querier. Calling a mutating query through it will
// fail against a real replica rather than silently writing to the primary.
func (db *DB) Read() *store.Queries { return store.New(db.reader) }

// Write runs fn inside one transaction on the primary, committing when fn
// returns nil and rolling back otherwise.
//
// Signup depends on this: the users row and its wallet ledger account are
// created together or not at all.
func (db *DB) Write(ctx context.Context, fn func(q *store.Queries) error) error {
	tx, err := db.writer.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(store.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// IsUniqueViolation reports whether err is a unique-constraint failure, and on
// which constraint.
//
// The constraint is the concurrency control for "one account per phone" and for
// handle and slug claims. Checking availability first and inserting second
// leaves a window between the two; letting the insert fail does not.
func IsUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	return constraint == "" || pgErr.ConstraintName == constraint
}

// IsNotFound reports whether a :one query matched no rows.
func IsNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
