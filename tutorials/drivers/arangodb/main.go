// Command arangodb runs one query against ArangoDB. It prints the name of
// each column, then the Go type and the value of each cell.
//
// AQL returns one document for RETURN. The driver turns the keys of the document into columns.
//
// Set ARANGODB_DSN to a DSN such as
//
//	arangodb://user:pass@host:8529/database?key=value
//
// and run the program from the tutorials directory:
//
//	ARANGODB_DSN='...' go run ./drivers/arangodb
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/arangodb"
)

const query = `RETURN { answer: 42, greeting: 'hello', price: 1.5, absent: null }`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("ARANGODB_DSN")
	if dsn == "" {
		return errors.New("the environment variable ARANGODB_DSN is empty")
	}
	db, err := sql.Open("arangodb", dsn)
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
