// Command oracle shows two strengths of the Oracle driver. It reads the types
// that older drivers lack, such as VECTOR and BOOLEAN, with the Go type of
// each. It also writes an error in the verbose layout of psql, with the line
// of the statement and a caret under the place of the error.
//
// VECTOR and BOOLEAN need Oracle 23ai or later. Set ORACLE_DSN to a DSN such as
//
//	oracle://user:pass@localhost:1521/FREEPDB1
//
// and run the program from the tutorials directory:
//
//	ORACLE_DSN='...' go run ./showcase/oracle
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/oracle"
)

const query = `SELECT
	TO_VECTOR('[1.5, 2.5, 3.5]', 3, FLOAT32) AS embedding,
	TRUE AS flag,
	INTERVAL '2 03:04:05' DAY TO SECOND AS elapsed,
	TIMESTAMP '2026-01-02 03:04:05.678' AS moment,
	CAST(NULL AS VARCHAR2(10)) AS absent
FROM dual`

// verboser is the interface of an error that can write itself in full.
type verboser interface {
	ErrVerbose(query string) string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		return errors.New("the environment variable ORACLE_DSN is empty")
	}
	db, err := sql.Open("oracle", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("running the query: %w", err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("reading the columns: %w", err)
	}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scanning the row: %w", err)
		}
		for i, col := range cols {
			fmt.Printf("%-10s %-14T %v\n", col, vals[i], vals[i])
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the rows: %w", err)
	}

	const bad = "select name\nfrom tutorial.no_such_table"
	_, err = db.ExecContext(ctx, bad)
	var v verboser
	if !errors.As(err, &v) {
		return fmt.Errorf("reading the error as a verboser: %w", err)
	}
	fmt.Println()
	fmt.Println(v.ErrVerbose(bad))
	return nil
}
