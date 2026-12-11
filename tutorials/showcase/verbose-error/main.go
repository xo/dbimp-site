// Command verbose-error shows what an error of a dbimp driver can tell a
// program. A bad statement gives the verbose text that psql shows for
// \errverbose. A wrong password matches dbimp.ErrAuthentication.
//
// The program reads the interfaces through types that it defines itself. It
// does not need to import the driver for them.
//
// Set CLICKHOUSE_DSN and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./showcase/verbose-error
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/xo/dbimp"
	_ "github.com/xo/dbimp/clickhouse"
)

// verboser is the interface of an error that can write itself in full.
type verboser interface {
	ErrVerbose(query string) string
}

// refuser is the interface of an error for a refused credential.
type refuser interface {
	AuthenticationRefused() bool
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()
	dsn := os.Getenv("CLICKHOUSE_DSN")
	if dsn == "" {
		return errors.New("the environment variable CLICKHOUSE_DSN is empty")
	}

	// Step 1: a statement with a typing mistake.
	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	const bad = "SELECT * FROM no_such_table"
	_, err = db.ExecContext(ctx, bad)
	var v verboser
	if !errors.As(err, &v) {
		return fmt.Errorf("reading the error as a verboser: %w", err)
	}
	fmt.Println(v.ErrVerbose(bad))

	// Step 2: the same server, with a wrong password.
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("parsing the DSN: %w", err)
	}
	u.User = url.UserPassword(u.User.Username(), "wrong-password")
	wrong, err := sql.Open("clickhouse", u.String())
	if err != nil {
		return fmt.Errorf("opening the database with a wrong password: %w", err)
	}
	defer wrong.Close()
	err = wrong.PingContext(ctx)
	var r refuser
	fmt.Println("errors.Is ErrAuthentication:", errors.Is(err, dbimp.ErrAuthentication))
	fmt.Println("errors.As refuser:", errors.As(err, &r) && r.AuthenticationRefused())
	return nil
}
