// Command maxcompute runs one query against Alibaba Cloud MaxCompute. It prints the name of
// each column, then the Go type and the value of each cell.
//
// MaxCompute is a hosted service, so this program was compiled and not run.
//
// Set MAXCOMPUTE_DSN to a DSN such as
//
//	maxcompute://<access key id>:<access key secret>@service.<region>.maxcompute.aliyun.com/<project>
//
// and run the program from the tutorials directory:
//
//	MAXCOMPUTE_DSN='...' go run ./drivers/maxcompute
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/maxcompute"
)

const query = `SELECT 42 AS answer, 'hello' AS greeting, CAST(1.50 AS DECIMAL(10, 2)) AS price, NULL AS absent`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("MAXCOMPUTE_DSN")
	if dsn == "" {
		return errors.New("the environment variable MAXCOMPUTE_DSN is empty")
	}
	db, err := sql.Open("maxcompute", dsn)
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
