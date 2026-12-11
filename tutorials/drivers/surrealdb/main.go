// Command surrealdb runs one query against SurrealDB. It prints the name of
// each column, then the Go type and the value of each cell.
//
// SurrealQL returns an object for RETURN. The driver turns the keys of the object into columns.
// SurrealDB sorts the keys of an object, so the columns come in the order of their names.
//
// Set SURREALDB_DSN to a DSN such as
//
//	surrealdb://user:pass@host:8000/namespace/database?key=value
//
// and run the program from the tutorials directory:
//
//	SURREALDB_DSN='...' go run ./drivers/surrealdb
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/surrealdb"
)

const query = `RETURN { answer: 42, greeting: 'hello', price: 1.5dec, absent: NULL }`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("SURREALDB_DSN")
	if dsn == "" {
		return errors.New("the environment variable SURREALDB_DSN is empty")
	}
	db, err := sql.Open("surrealdb", dsn)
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
