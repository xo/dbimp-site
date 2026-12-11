// Command roundtrip writes values of several types to ClickHouse through
// placeholders, reads them back and compares them. It prints ok for each
// type that comes back equal.
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./showcase/roundtrip
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/cockroachdb/apd/v3"

	"github.com/xo/dbimp"
	_ "github.com/xo/dbimp/clickhouse"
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
	const create = `CREATE TABLE tutorial_roundtrip (
		price Decimal(18, 4), day Date, at DateTime64(3, 'UTC'),
		note Nullable(String), name String, flag Bool
	) ENGINE = MergeTree ORDER BY name`
	if _, err := db.ExecContext(ctx, "DROP TABLE IF EXISTS tutorial_roundtrip"); err != nil {
		return fmt.Errorf("dropping the old table: %w", err)
	}
	if _, err := db.ExecContext(ctx, create); err != nil {
		return fmt.Errorf("creating the table: %w", err)
	}
	defer db.ExecContext(context.WithoutCancel(ctx), "DROP TABLE tutorial_roundtrip")

	price, _, err := apd.NewFromString("12345.6789")
	if err != nil {
		return fmt.Errorf("reading the decimal: %w", err)
	}
	day, err := dbimp.ParseDate("2026-01-02")
	if err != nil {
		return fmt.Errorf("reading the date: %w", err)
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 678_000_000, time.UTC)
	_, err = db.ExecContext(ctx,
		"INSERT INTO tutorial_roundtrip (price, day, at, note, name, flag) VALUES (?, ?, ?, ?, ?, ?)",
		price, day, at, nil, "héllo, 世界", true)
	if err != nil {
		return fmt.Errorf("inserting the row: %w", err)
	}

	var (
		gotPrice *apd.Decimal
		gotDay   dbimp.Date
		gotAt    time.Time
		gotNote  sql.Null[string]
		gotName  string
		gotFlag  bool
	)
	err = db.QueryRowContext(ctx, "SELECT price, day, at, note, name, flag FROM tutorial_roundtrip").
		Scan(&gotPrice, &gotDay, &gotAt, &gotNote, &gotName, &gotFlag)
	if err != nil {
		return fmt.Errorf("reading the row: %w", err)
	}
	report("decimal", gotPrice.Cmp(price) == 0)
	report("date", gotDay == day)
	report("time", gotAt.Equal(at))
	report("null", !gotNote.Valid)
	report("string", gotName == "héllo, 世界")
	report("bool", gotFlag)
	return nil
}

// report prints ok for a type that came back equal, and differs otherwise.
func report(name string, equal bool) {
	if equal {
		fmt.Printf("%s ok\n", name)
		return
	}
	fmt.Printf("%s differs\n", name)
}
