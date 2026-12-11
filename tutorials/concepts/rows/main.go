// Command rows shows how a driver describes a result. The columns keep the
// order of the statement, and not the order of their names. ColumnTypes gives
// the type of each column. A column that holds NULL scans into sql.Null[T].
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./concepts/rows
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
	'z' AS zebra,
	toInt32(1) AS apple,
	CAST(NULL AS Nullable(String)) AS maybe_text,
	CAST(5 AS Nullable(Int64)) AS maybe_int`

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

	types, err := rows.ColumnTypes()
	if err != nil {
		return fmt.Errorf("reading the column types: %w", err)
	}
	for i, t := range types {
		nullable, _ := t.Nullable()
		fmt.Printf("column %d: %s, database type %s, Go type %s, nullable %t\n",
			i+1, t.Name(), t.DatabaseTypeName(), t.ScanType(), nullable)
	}

	for rows.Next() {
		var (
			zebra string
			apple int64
			text  sql.Null[string]
			num   sql.Null[int64]
		)
		if err := rows.Scan(&zebra, &apple, &text, &num); err != nil {
			return fmt.Errorf("scanning the row: %w", err)
		}
		fmt.Printf("zebra %q, apple %d\n", zebra, apple)
		fmt.Printf("maybe_text valid %t, maybe_int valid %t value %d\n", text.Valid, num.Valid, num.V)
	}
	return rows.Err()
}
