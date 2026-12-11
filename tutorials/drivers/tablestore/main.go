// Command tablestore runs one query against Alibaba Cloud Tablestore. It prints the name of
// each column, then the Go type and the value of each cell.
//
// Tablestore is a hosted service, so this program was compiled and not run.
// The SQL of Tablestore reads a table and has no query of literals. The table demo must exist.
//
// Set TABLESTORE_DSN to a DSN such as
//
//	tablestore://key:secret@instance.region.ots.aliyuncs.com/instance
//
// and run the program from the tutorials directory:
//
//	TABLESTORE_DSN='...' go run ./drivers/tablestore
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/tablestore"
)

const query = `SELECT * FROM demo LIMIT 3`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("TABLESTORE_DSN")
	if dsn == "" {
		return errors.New("the environment variable TABLESTORE_DSN is empty")
	}
	db, err := sql.Open("tablestore", dsn)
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
