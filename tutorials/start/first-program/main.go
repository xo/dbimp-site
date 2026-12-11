// Command first-program is the smallest useful program for a dbimp driver.
// It opens ClickHouse, runs one query and prints each row.
//
// Set CLICKHOUSE_DSN to a DSN such as clickhouse://user:pass@localhost:8123/
// and run the program from the tutorials directory:
//
//	CLICKHOUSE_DSN='...' go run ./start/first-program
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/xo/dbimp/clickhouse"
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("clickhouse", os.Getenv("CLICKHOUSE_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, "SELECT number, toString(number * number) FROM numbers(5)")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var n int64
		var square string
		if err := rows.Scan(&n, &square); err != nil {
			log.Fatal(err)
		}
		fmt.Println(n, square)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
}
