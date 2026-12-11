// Command sqlite uses sqlite3wasm, a SQLite driver with no cgo and no server.
// It creates a table in memory, inserts rows, reads them back with their Go
// types, and streams a larger result.
//
// Run the program from the tutorials directory:
//
//	go run ./showcase/sqlite
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/sqlite3wasm"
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
	db, err := sql.Open("sqlite3wasm", ":memory:")
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	// ":memory:" is one database for one connection, so the program keeps one.
	db.SetMaxOpenConns(1)

	if _, err := db.ExecContext(ctx, "CREATE TABLE book (id INTEGER PRIMARY KEY, title TEXT, price REAL, note TEXT)"); err != nil {
		return fmt.Errorf("creating the table: %w", err)
	}
	for _, b := range []struct {
		title string
		price float64
		note  any
	}{
		{"Dune", 9.99, "classic"},
		{"Emma", 4.5, nil},
	} {
		if _, err := db.ExecContext(ctx, "INSERT INTO book (title, price, note) VALUES (?, ?, ?)", b.title, b.price, b.note); err != nil {
			return fmt.Errorf("inserting %s: %w", b.title, err)
		}
	}

	rows, err := db.QueryContext(ctx, "SELECT id, title, price, note FROM book ORDER BY id")
	if err != nil {
		return fmt.Errorf("reading the books: %w", err)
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
			return fmt.Errorf("scanning a book: %w", err)
		}
		for i, col := range cols {
			fmt.Printf("%s %T %v\n", col, vals[i], vals[i])
		}
		fmt.Println()
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the books: %w", err)
	}

	// A recursive query makes a million rows, and the driver streams them.
	const stream = `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 1000000)
		SELECT i FROM n`
	big, err := db.QueryContext(ctx, stream)
	if err != nil {
		return fmt.Errorf("streaming the rows: %w", err)
	}
	defer big.Close()
	var count, sum int64
	for big.Next() {
		var i int64
		if err := big.Scan(&i); err != nil {
			return fmt.Errorf("scanning row %d: %w", count+1, err)
		}
		count++
		sum += i
	}
	if err := big.Err(); err != nil {
		return fmt.Errorf("streaming the rows: %w", err)
	}
	fmt.Printf("rows %d, sum %d\n", count, sum)
	return nil
}
