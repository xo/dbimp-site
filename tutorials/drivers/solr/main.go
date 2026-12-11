// Command solr runs one query against Apache Solr. It prints the name of each
// column, then the Go type and the value of each cell.
//
// Solr SQL reads a collection, and it has no query of literals. So the program
// first adds two documents to the collection that the DSN names, with the
// update handler of Solr, which is plain HTTP. It then runs the query, and it
// deletes the documents at the end.
//
// Set SOLR_DSN to a DSN such as
//
//	solr://user:pass@host:8983/collection
//
// and run the program from the tutorials directory:
//
//	SOLR_DSN='...' go run ./drivers/solr
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"

	_ "github.com/xo/dbimp/solr"
)

const (
	query  = "SELECT id, name_s, size_i FROM %s WHERE id LIKE 'tutorial_%%' ORDER BY id"
	add    = `{"add": {"doc": {"id": "tutorial_1", "name_s": "hello", "size_i": 42}}, "add": {"doc": {"id": "tutorial_2", "size_i": 7}}}`
	remove = `{"delete": {"query": "id:tutorial_*"}}`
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
	dsn := os.Getenv("SOLR_DSN")
	if dsn == "" {
		return errors.New("the environment variable SOLR_DSN is empty")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("parsing the DSN: %w", err)
	}
	collection := strings.Trim(u.Path, "/")
	if err := update(ctx, u, collection, add); err != nil {
		return err
	}
	defer update(context.WithoutCancel(ctx), u, collection, remove)

	db, err := sql.Open("solr", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, fmt.Sprintf(query, collection))
	if err != nil {
		return fmt.Errorf("running the query: %w", err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("reading the columns: %w", err)
	}
	for n := 1; rows.Next(); n++ {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scanning row %d: %w", n, err)
		}
		fmt.Printf("row %d\n", n)
		for i, col := range cols {
			fmt.Printf("  %s %T %v\n", col, vals[i], vals[i])
		}
	}
	return rows.Err()
}

// update posts a JSON update to the collection and commits it.
func update(ctx context.Context, u *url.URL, collection, body string) error {
	target := url.URL{Scheme: "http", Host: u.Host, Path: "/solr/" + collection + "/update", RawQuery: "commit=true"}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("building the update request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if u.User != nil {
		password, _ := u.User.Password()
		req.SetBasicAuth(u.User.Username(), password)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending the update: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("sending the update: status %s", res.Status)
	}
	return nil
}
