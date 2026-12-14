// Command dynamodb makes a table, puts two items in it, runs one PartiQL query
// against Amazon DynamoDB and prints the result. For each row it prints the name
// of each column, then the Go type and the value of each cell. It deletes the
// table when it ends, if it made the table.
//
// PartiQL of DynamoDB has no statement that makes a table, and the driver sends
// no DDL. So the program makes the table with the API CreateTable. It signs that
// request with dbimp.SignV4, the AWS Signature Version 4 code that the root
// package exports, and it reads the key, the secret and the region from the DSN.
// If the table exists, the program stops with an error and leaves it alone.
//
// Set DYNAMODB_DSN to a DSN such as
//
//	dynamodb://key:secret@host:port?region=us-east-1
//
// and run the program from the tutorials directory:
//
//	DYNAMODB_DSN='...' go run ./drivers/dynamodb
package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/xo/dbimp"
	"github.com/xo/dbimp/dynamodb"
)

const (
	table = "dbimp_tutorial"
	query = `SELECT * FROM dbimp_tutorial`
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
	dsn := os.Getenv("DYNAMODB_DSN")
	if dsn == "" {
		return errors.New("the environment variable DYNAMODB_DSN is empty")
	}
	cfg, err := dynamodb.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parsing the DSN: %w", err)
	}
	// The setup step: make the table, and delete it when the program ends.
	if _, err := call(ctx, cfg, "CreateTable", `{"TableName":"`+table+`","BillingMode":"PAY_PER_REQUEST",`+
		`"AttributeDefinitions":[{"AttributeName":"id","AttributeType":"N"}],`+
		`"KeySchema":[{"AttributeName":"id","KeyType":"HASH"}]}`); err != nil {
		return fmt.Errorf("making the table %s: %w", table, err)
	}
	defer call(context.WithoutCancel(ctx), cfg, "DeleteTable", `{"TableName":"`+table+`"}`)
	for {
		out, err := call(ctx, cfg, "DescribeTable", `{"TableName":"`+table+`"}`)
		if err != nil {
			return fmt.Errorf("waiting for the table %s: %w", table, err)
		}
		if bytes.Contains(out, []byte(`"TableStatus":"ACTIVE"`)) {
			break
		}
		time.Sleep(time.Second)
	}

	db, err := sql.Open("dynamodb", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
	for _, stmt := range []string{
		`INSERT INTO ` + table + ` VALUE {'id': 1, 'name': 'first', 'price': 1.5, 'tags': ['a', 'b']}`,
		`INSERT INTO ` + table + ` VALUE {'id': 2, 'name': 'second'}`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("running %q: %w", stmt, err)
		}
	}
	rows, err := db.QueryContext(ctx, query)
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
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading the rows: %w", err)
	}
	return nil
}

// call sends the operation op of the DynamoDB API with a body of JSON, signed
// with AWS Signature Version 4, and returns the body of the answer. It returns
// an error for any status but 200, such as the error of CreateTable for a table
// that exists.
func call(ctx context.Context, cfg *dynamodb.Config, op, body string) ([]byte, error) {
	scheme := "https"
	if !cfg.TLS {
		scheme = "http"
	}
	host := cfg.Host
	if cfg.Port != 0 {
		host = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, scheme+"://"+host+"/", strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-amz-json-1.0")
	req.Header.Set("X-Amz-Target", "DynamoDB_20120810."+op)
	dbimp.SignV4(req, []byte(body), cfg.User, cfg.Password, cfg.Region, "dynamodb", time.Now())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", res.Status, out)
	}
	return out, nil
}
