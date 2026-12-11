// Command portable runs the same query on any driver that it imports. It takes
// the name of the driver and a DSN as arguments:
//
//	go run ./showcase/portable rqlite "$RQLITE_DSN"
//
// The program does not read the DSN from the environment, and it never prints
// it. The three drivers below take the same SQL, so the query is the same.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/dbimp/clickhouse"
	_ "github.com/xo/dbimp/libsql"
	_ "github.com/xo/dbimp/rqlite"
)

const query = "SELECT 1 + 1 AS two, 'text' AS s"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if len(args) != 2 {
		return errors.New("usage: portable <driver> <dsn>")
	}
	name, dsn := args[0], args[1]
	db, err := sql.Open(name, dsn)
	if err != nil {
		return fmt.Errorf("opening the %s database: %w", name, err)
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("running the query on %s: %w", name, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("reading the columns: %w", err)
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
			fmt.Printf("%s %T %v\n", col, vals[i], vals[i])
		}
	}
	return rows.Err()
}
