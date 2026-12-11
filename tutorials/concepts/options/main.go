// Command options sets options for one statement. An option is a function
// that a driver defines, such as clickhouse.WithParameter. A program passes it
// as an argument of the statement, or sets it for every statement that uses a
// context. An option that comes later wins.
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./concepts/options
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/xo/dbimp/clickhouse"
)

const setting = "SELECT getSetting('max_threads')"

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

	// An option as an argument applies to this statement only.
	var n int64
	err = db.QueryRowContext(ctx, setting, clickhouse.WithParameter("max_threads", 2)).Scan(&n)
	if err != nil {
		return fmt.Errorf("reading the setting with an argument: %w", err)
	}
	fmt.Println("argument: max_threads =", n)

	// An option in the context applies to every statement that uses it.
	ctxOpts := clickhouse.WithOptions(ctx, clickhouse.WithParameter("max_threads", 3))
	if err := db.QueryRowContext(ctxOpts, setting).Scan(&n); err != nil {
		return fmt.Errorf("reading the setting with a context: %w", err)
	}
	fmt.Println("context: max_threads =", n)

	// The argument comes after the context, so it wins.
	err = db.QueryRowContext(ctxOpts, setting, clickhouse.WithParameter("max_threads", 4)).Scan(&n)
	if err != nil {
		return fmt.Errorf("reading the setting with both: %w", err)
	}
	fmt.Println("both: max_threads =", n)

	// An option can also make the statement safe to run.
	readonly := clickhouse.WithOptions(ctx, clickhouse.WithReadonly(true))
	_, err = db.ExecContext(readonly, "CREATE TABLE tutorial_never (x UInt8) ENGINE = Memory")
	fmt.Println("a write in a read only context fails:", err != nil)
	return nil
}
