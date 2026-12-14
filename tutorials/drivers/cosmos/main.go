// Command cosmos runs one query against Azure Cosmos DB. It prints the name of
// each column, then the Go type and the value of each cell.
//
// The query needs no data, but the DSN names a database and a container, and
// they must exist. The program makes them first, with the REST API of Cosmos
// DB, if they do not exist. The driver sends no DDL, so the program signs those
// two requests itself, with the master key of the DSN, as the REST API takes
// it, and it uses only the standard library. It leaves a database and a
// container that it found, and it deletes only the ones that it made.
//
// Set COSMOS_DSN to a DSN such as
//
//	cosmos://x:key@host:port/database/container
//
// and run the program from the tutorials directory:
//
//	COSMOS_DSN='...' go run ./drivers/cosmos
package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/xo/dbimp"
	"github.com/xo/dbimp/cosmos"
)

const query = `SELECT 42 AS answer, 'hello' AS greeting, 1.5 AS price`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dsn := os.Getenv("COSMOS_DSN")
	if dsn == "" {
		return errors.New("the environment variable COSMOS_DSN is empty")
	}
	cfg, err := cosmos.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parsing the DSN: %w", err)
	}
	if cfg.Database == "" || cfg.Container == "" {
		return errors.New("the DSN must name a database and a container")
	}
	// The setup step: make the database and the container if they do not exist.
	api := newAPI(cfg)
	madeDB, err := api.make(ctx, "/dbs", "", `{"id":"`+cfg.Database+`"}`)
	if err != nil {
		return fmt.Errorf("making the database %s: %w", cfg.Database, err)
	}
	if madeDB {
		defer api.remove(context.WithoutCancel(ctx), "/dbs/"+cfg.Database)
	}
	madeContainer, err := api.make(ctx, "/dbs/"+cfg.Database+"/colls", "/dbs/"+cfg.Database,
		`{"id":"`+cfg.Container+`","partitionKey":{"paths":["/id"],"kind":"Hash"}}`)
	if err != nil {
		return fmt.Errorf("making the container %s: %w", cfg.Container, err)
	}
	if madeContainer && !madeDB {
		defer api.remove(context.WithoutCancel(ctx), "/dbs/"+cfg.Database+"/colls/"+cfg.Container)
	}

	db, err := sql.Open("cosmos", dsn)
	if err != nil {
		return fmt.Errorf("opening the database: %w", err)
	}
	defer db.Close()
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

// api sends the signed requests of the setup step.
type api struct {
	cfg    *cosmos.Config
	client *http.Client
}

func newAPI(cfg *cosmos.Config) *api {
	// The emulator makes a certificate for itself, so the DSN of a test server
	// has insecure=true. The driver reads the same key.
	tc := &tls.Config{InsecureSkipVerify: cfg.Insecure}
	return &api{cfg: cfg, client: dbimp.NewClient(dbimp.NewTransport(tc), false)}
}

// make creates the resource that body describes with a POST to path, where
// parent is the link of the parent of the new resource. It returns true if it
// made the resource, and false if the resource existed already (status 409).
func (a *api) make(ctx context.Context, path, parent, body string) (bool, error) {
	status, out, err := a.send(ctx, http.MethodPost, path, "dbs", parent, body)
	switch {
	case err != nil:
		return false, err
	case status == http.StatusCreated:
		return true, nil
	case status == http.StatusConflict:
		return false, nil
	}
	return false, fmt.Errorf("status %d: %s", status, out)
}

// remove deletes the resource at path.
func (a *api) remove(ctx context.Context, path string) {
	rtype := "colls"
	if strings.Count(path, "/") == 2 {
		rtype = "dbs"
	}
	a.send(ctx, http.MethodDelete, path, rtype, strings.TrimPrefix(path, "/"), "")
}

// send signs and sends one request. The master key signs the lower case verb,
// the type of the resource, the link of the resource, and the lower case date,
// and the Authorization header holds the URL encoding of the signature.
func (a *api) send(ctx context.Context, method, path, rtype, link, body string) (int, []byte, error) {
	if method == http.MethodPost {
		// A POST to a list is signed with the type of the list and the
		// link of its parent.
		rtype = path[strings.LastIndex(path, "/")+1:]
		link = strings.TrimPrefix(link, "/")
	}
	key, err := base64.StdEncoding.DecodeString(a.cfg.Key)
	if err != nil {
		return 0, nil, errors.New("reading the master key: it is not base64 text")
	}
	date := strings.ToLower(time.Now().UTC().Format(http.TimeFormat))
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s\n%s\n%s\n%s\n\n", strings.ToLower(method), rtype, link, date)
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	scheme := "https"
	if !a.cfg.TLS {
		scheme = "http"
	}
	host := a.cfg.Host
	if a.cfg.Port != 0 {
		host = net.JoinHostPort(a.cfg.Host, strconv.Itoa(a.cfg.Port))
	}
	req, err := http.NewRequestWithContext(ctx, method, scheme+"://"+host+path, strings.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Ms-Version", "2018-12-31")
	req.Header.Set("X-Ms-Date", date)
	req.Header.Set("Authorization", url.QueryEscape("type=master&ver=1.0&sig="+sig))
	res, err := a.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(res.Body)
	return res.StatusCode, out, err
}
