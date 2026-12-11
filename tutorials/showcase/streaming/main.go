// Command streaming reads five million rows from ClickHouse and shows that
// the heap stays small. The driver decodes one row at a time, so the program
// never holds the result.
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./showcase/streaming
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"

	_ "github.com/xo/dbimp/clickhouse"
)

const (
	total    = 5_000_000
	heapMax  = 64 << 20
	progress = 100_000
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
	dsn := os.Getenv("CLICKHOUSE_DSN")
	if dsn == "" {
		return errors.New("the environment variable CLICKHOUSE_DSN is empty")
	}
	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, fmt.Sprintf("SELECT number, toString(number) FROM numbers(%d)", total))
	if err != nil {
		return fmt.Errorf("running the query: %w", err)
	}
	defer rows.Close()
	var (
		count, sum int64
		peak       uint64
		stats      runtime.MemStats
	)
	for rows.Next() {
		var n int64
		var text string
		if err := rows.Scan(&n, &text); err != nil {
			return fmt.Errorf("scanning row %d: %w", count+1, err)
		}
		count++
		sum += n
		if count%progress == 0 {
			runtime.ReadMemStats(&stats)
			peak = max(peak, stats.HeapAlloc)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the rows: %w", err)
	}
	fmt.Printf("rows %d, sum %d, heap under %d MiB: %t\n", count, sum, heapMax>>20, peak < heapMax)
	return nil
}
