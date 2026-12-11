// Command odbc shows that the ODBC driver gives the Go types of the dbimp
// kinds, whatever the database. The ODBC driver of the database sends its own
// type names, and this driver maps each one to a kind: a decimal is an
// *apd.Decimal, a date is a dbimp.Date and a timestamp with no zone is a
// dbimp.LocalDateTime.
//
// This program reads PostgreSQL through the ODBC driver PostgreSQL Unicode.
// It needs the ODBC driver manager of the system, such as unixODBC, and the
// ODBC driver of PostgreSQL. Set ODBC_DSN to a DSN such as
//
//	odbc+PostgreSQL+Unicode://user:pass@localhost:5432/dbname
//
// and run the program from the tutorials directory:
//
//	ODBC_DSN='...' go run ./showcase/odbc
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/signal"

	_ "github.com/xo/odbc"
)

const query = `SELECT
	42::int4 AS int4_value,
	9223372036854775807::int8 AS int8_value,
	1.5::float8 AS float_value,
	12345.6789::numeric(10, 4) AS decimal_value,
	'text'::text AS text_value,
	true AS bool_value,
	DATE '2026-01-02' AS date_value,
	TIME '03:04:05' AS time_value,
	TIMESTAMP '2026-01-02 03:04:05' AS timestamp_value,
	'\xdeadbeef'::bytea AS bytes_value,
	NULL::text AS null_value`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("ODBC_DSN")
	if dsn == "" {
		return errors.New("the environment variable ODBC_DSN is empty")
	}
	db, err := sql.Open("odbc", dsn)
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
			fmt.Printf("%-16s %-28s %-22T %v\n", col.Name(), col.DatabaseTypeName(), vals[i], vals[i])
		}
	}
	return rows.Err()
}
