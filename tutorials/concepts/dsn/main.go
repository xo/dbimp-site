// Command dsn builds a DSN with net/url and shows what the ClickHouse driver
// reads from it. It needs no server. A DSN is a URL whose scheme is the name
// of the driver.
//
// Run the program from the tutorials directory:
//
//	go run ./concepts/dsn
package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/xo/dbimp"
	"github.com/xo/dbimp/clickhouse"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	// net/url escapes the password, so a character such as @ is safe.
	u := url.URL{
		Scheme:   "clickhouse",
		User:     url.UserPassword("analyst", "p@ss/word"),
		Host:     "db.example.com:8443",
		Path:     "/sales",
		RawQuery: url.Values{"tls": {"true"}}.Encode(),
	}
	fmt.Println("dsn:", u.Redacted())

	cfg, err := clickhouse.ParseDSN(u.String())
	if err != nil {
		return fmt.Errorf("parsing the DSN: %w", err)
	}
	fmt.Println("host:", cfg.Host)
	fmt.Println("port:", cfg.Port)
	fmt.Println("tls:", cfg.TLS)
	fmt.Println("user:", cfg.User)
	fmt.Println("password length:", len(cfg.Password))
	fmt.Println("database:", cfg.Database)

	// A driver refuses a key that it does not know, so a typo is an error.
	u.RawQuery = "tsl=true"
	_, err = clickhouse.ParseDSN(u.String())
	fmt.Println("unknown key:", errors.Is(err, dbimp.ErrUnknownKey))

	// A driver refuses the scheme of another driver.
	u.RawQuery = ""
	u.Scheme = "postgres"
	_, err = clickhouse.ParseDSN(u.String())
	fmt.Println("wrong scheme:", errors.Is(err, dbimp.ErrScheme))
	return nil
}
