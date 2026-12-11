// Command odbc runs one query against Any database that has an ODBC driver. It prints the name of
// each column, then the Go type and the value of each cell.
//
// This query is for PostgreSQL through the ODBC driver PostgreSQL Unicode. Change the query for another database.
//
// Set ODBC_DSN to a DSN such as
//
//	odbc+PostgreSQL+Unicode://user:pass@localhost:5432/dbname
//
// and run the program from the tutorials directory:
//
//	ODBC_DSN='...' go run ./drivers/odbc
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/odbc"
)

const query = `SELECT 42 AS answer, 'hello' AS greeting, 1.50::numeric(10, 2) AS price, DATE '2026-01-02' AS day, NULL AS absent`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("ODBC_DSN")
	if dsn == "" {
		return errors.New("the environment variable ODBC_DSN is empty")
	}
	db, err := sql.Open("odbc", dsn)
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
	for n := 1; rows.Next(); n++ {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scanning row %d: %w", n, err)
		}
		fmt.Printf("row %d\n", n)
		for i, col := range cols {
			fmt.Printf("  %s %T %v\n", col, vals[i], vals[i])
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the rows: %w", err)
	}
	return nil
}
