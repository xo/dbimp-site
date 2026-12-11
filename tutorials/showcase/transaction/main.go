// Command transaction shows a rollback and a commit on libSQL. It counts the
// rows in a table after each step.
//
// Set LIBSQL_DSN and run the program from the tutorials directory:
//
//	LIBSQL_DSN='...' go run ./showcase/transaction
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/libsql"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("LIBSQL_DSN")
	if dsn == "" {
		return errors.New("the environment variable LIBSQL_DSN is empty")
	}
	db, err := sql.Open("libsql", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	for _, stmt := range []string{
		"DROP TABLE IF EXISTS tutorial_accounts",
		"CREATE TABLE tutorial_accounts (name TEXT, balance INTEGER)",
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("running %q: %w", stmt, err)
		}
	}
	defer db.ExecContext(context.WithoutCancel(ctx), "DROP TABLE tutorial_accounts")

	// The first transaction inserts a row and rolls back.
	if err := insert(ctx, db, "ada", 100, false); err != nil {
		return err
	}
	if err := count(ctx, db, "after the rollback"); err != nil {
		return err
	}
	// The second transaction inserts a row and commits.
	if err := insert(ctx, db, "grace", 200, true); err != nil {
		return err
	}
	return count(ctx, db, "after the commit")
}

// insert adds one row in a transaction, then commits or rolls back.
func insert(ctx context.Context, db *sql.DB, name string, balance int, commit bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning the transaction: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "INSERT INTO tutorial_accounts (name, balance) VALUES (?, ?)", name, balance); err != nil {
		return fmt.Errorf("inserting %s: %w", name, err)
	}
	var inside int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM tutorial_accounts").Scan(&inside); err != nil {
		return fmt.Errorf("counting inside the transaction: %w", err)
	}
	fmt.Println("rows inside the transaction:", inside)
	if !commit {
		return tx.Rollback()
	}
	return tx.Commit()
}

// count prints the number of rows that other connections see.
func count(ctx context.Context, db *sql.DB, when string) error {
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM tutorial_accounts").Scan(&n); err != nil {
		return fmt.Errorf("counting the rows %s: %w", when, err)
	}
	fmt.Printf("rows %s: %d\n", when, n)
	return nil
}
