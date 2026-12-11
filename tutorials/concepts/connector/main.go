// Command connector opens ClickHouse without a DSN string. It builds a Config,
// gives it to NewConnector and passes the connector to sql.OpenDB. A program
// that holds its own settings uses this form, and the driver reads no
// environment variable.
//
// The program reads CLICKHOUSE_DSN only to find the host, the port and the
// credential for this tutorial. Run it from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./concepts/connector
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
	// ParseDSN fills a Config. A program can also write the fields itself.
	cfg, err := clickhouse.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parsing the DSN: %w", err)
	}
	cfg.Database = "default"

	// The connector owns the HTTP transport, and every connection shares it.
	connector := clickhouse.NewConnector(*cfg)
	defer connector.Close()
	db := sql.OpenDB(connector)
	defer db.Close()

	var msg string
	if err := db.QueryRowContext(ctx, "SELECT 'connected to database ' || currentDatabase()").Scan(&msg); err != nil {
		return fmt.Errorf("running the query: %w", err)
	}
	fmt.Println(msg)
	fmt.Println("the driver name:", clickhouse.Name)
	return nil
}
