// Command cassandra reads a table of a thousand rows in pages of one hundred
// rows. The driver asks Cassandra for one page at a time, so a program holds
// one page and not the table. The table also shows a NULL, a list and a UUID
// as Go values.
//
// Set CASSANDRA_DSN to a DSN such as
//
//	cassandra://user:pass@localhost:9042/
//
// and run the program from the tutorials directory:
//
//	CASSANDRA_DSN='...' go run ./showcase/cassandra
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"uuid"

	"github.com/xo/cassandra"
)

const (
	rowCount = 1000
	pageSize = 100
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
	dsn := os.Getenv("CASSANDRA_DSN")
	if dsn == "" {
		return errors.New("the environment variable CASSANDRA_DSN is empty")
	}
	db, err := sql.Open("cassandra", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	for _, stmt := range []string{
		"CREATE KEYSPACE IF NOT EXISTS tutorial WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1}",
		"DROP TABLE IF EXISTS tutorial.readings",
		"CREATE TABLE tutorial.readings (id uuid PRIMARY KEY, n int, note text, tags list<text>)",
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("running %q: %w", stmt, err)
		}
	}
	defer db.ExecContext(context.WithoutCancel(ctx), "DROP KEYSPACE tutorial")

	for n := 1; n <= rowCount; n++ {
		var note any // nil is written as a NULL
		if n%2 == 0 {
			note = "even"
		}
		_, err := db.ExecContext(ctx, "INSERT INTO tutorial.readings (id, n, note, tags) VALUES (?, ?, ?, ?)",
			uuid.NewV7(), n, note, []string{"a", "b"})
		if err != nil {
			return fmt.Errorf("inserting row %d: %w", n, err)
		}
	}

	rows, err := db.QueryContext(ctx, "SELECT id, n, note, tags FROM tutorial.readings", cassandra.WithPageSize(pageSize))
	if err != nil {
		return fmt.Errorf("reading the table: %w", err)
	}
	defer rows.Close()
	var count, sum, nulls int
	for rows.Next() {
		var (
			id   uuid.UUID
			n    int64
			note sql.Null[string]
			tags []string
		)
		if err := rows.Scan(&id, &n, &note, &tags); err != nil {
			return fmt.Errorf("scanning row %d: %w", count+1, err)
		}
		count++
		sum += int(n)
		if !note.Valid {
			nulls++
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the rows: %w", err)
	}
	fmt.Printf("page size %d, rows %d, sum %d, NULL notes %d\n", pageSize, count, sum, nulls)
	return nil
}
