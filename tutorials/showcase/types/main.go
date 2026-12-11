// Command types shows the Go type that the ClickHouse driver gives each kind
// of value. A decimal is an *apd.Decimal and keeps every digit. A date is a
// dbimp.Date. A NULL is nil, never a zero value. An array is a []any.
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./showcase/types
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/clickhouse"
)

const query = `SELECT
	toDecimal128('12345678901234567890.123456789', 9) AS big_decimal,
	toDate('2026-01-02') AS day,
	toDateTime64('2026-01-02 03:04:05.678', 3, 'UTC') AS instant,
	CAST(NULL AS Nullable(Int32)) AS absent,
	toNullable(7) AS present,
	[1, 2, 3] AS numbers,
	toUUID('61f0c404-5cb3-11e7-907b-a6006ad3dba0') AS id,
	toUInt64(18446744073709551615) AS biggest,
	true AS flag`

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
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("running the query: %w", err)
	}
	defer rows.Close()
	cols, err := rows.ColumnTypes()
	if err != nil {
		return fmt.Errorf("reading the column types: %w", err)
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
			fmt.Printf("%-12s %-22s %-16T %v\n", col.Name(), col.DatabaseTypeName(), vals[i], vals[i])
		}
	}
	return rows.Err()
}
