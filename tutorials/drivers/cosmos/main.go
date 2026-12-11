// Command cosmos runs one query against Azure Cosmos DB. It prints the name of
// each column, then the Go type and the value of each cell.
//
// Cosmos DB is a hosted service, so this program was compiled and not run.
// The query needs no data, but the DSN names a database and a container.
//
// Set COSMOS_DSN to a DSN such as
//
//	cosmos://x:key@host:port/database/container
//
// and run the program from the tutorials directory:
//
//	COSMOS_DSN='...' go run ./drivers/cosmos
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/cosmos"
)

const query = `SELECT 42 AS answer, 'hello' AS greeting, 1.5 AS price`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("COSMOS_DSN")
	if dsn == "" {
		return errors.New("the environment variable COSMOS_DSN is empty")
	}
	db, err := sql.Open("cosmos", dsn)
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
