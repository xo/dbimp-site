// Command dynamodb runs one query against Amazon DynamoDB. It prints the name of
// each column, then the Go type and the value of each cell.
//
// PartiQL of DynamoDB cannot run a query of literals, so it needs a table.
// Create the table first, for example with the AWS command line: aws dynamodb create-table. The program does not sign requests for the API, so it cannot do it.
// DynamoDB is not started by this tutorial, so this program was compiled and not run.
//
// Set DYNAMODB_DSN to a DSN such as
//
//	dynamodb://key:secret@host:port?region=us-east-1
//
// and run the program from the tutorials directory:
//
//	DYNAMODB_DSN='...' go run ./drivers/dynamodb
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/dynamodb"
)

const query = `SELECT * FROM demo`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("DYNAMODB_DSN")
	if dsn == "" {
		return errors.New("the environment variable DYNAMODB_DSN is empty")
	}
	db, err := sql.Open("dynamodb", dsn)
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
