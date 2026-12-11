// Command cancel stops a long query with a context deadline. The driver sends
// a cancel to ClickHouse, and the same *sql.DB answers the next query.
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./showcase/cancel
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/xo/dbimp/clickhouse"
)

// slow takes about three seconds: one second for each of three rows.
const slow = "SELECT sleepEachRow(1) FROM numbers(3) SETTINGS max_block_size = 1"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := os.Getenv("CLICKHOUSE_DSN")
	if dsn == "" {
		return errors.New("the environment variable CLICKHOUSE_DSN is empty")
	}
	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = drain(ctx, db, slow)
	fmt.Println("deadline exceeded:", errors.Is(err, context.DeadlineExceeded))
	fmt.Println("stopped before the query could finish:", time.Since(start) < 2*time.Second)

	var one int
	if err := db.QueryRowContext(context.Background(), "SELECT 1").Scan(&one); err != nil {
		return fmt.Errorf("running SELECT 1 after the cancel: %w", err)
	}
	fmt.Println("SELECT 1 answers:", one)
	return nil
}

// drain runs a query and reads every row of it. It returns the first error.
func drain(ctx context.Context, db *sql.DB, query string) error {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("running the query: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the rows: %w", err)
	}
	return nil
}
