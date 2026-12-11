---
title: dbimp, database/sql drivers for databases over HTTP
description: Pure Go database/sql drivers for 28 databases that take queries over HTTP, plus four sister drivers. Standard library only, no cgo, with real recordings.
template: splash
---

dbimp is a Go module of `database/sql` drivers for databases that have no idiomatic Go driver and take queries over HTTP. Each driver is pure Go, uses the standard library and needs no cgo. The same drivers serve usql and dbtpl.

```go
import (
	"database/sql"

	_ "github.com/xo/dbimp/clickhouse"
)

db, err := sql.Open("clickhouse", "clickhouse://default:secret@localhost:8123/default")
if err != nil {
	log.Fatal(err)
}
rows, err := db.QueryContext(ctx, "SELECT number FROM numbers(5)")
```

- [Install a driver](/start/install/) and write [a first program](/start/first-program/).
- [Choose a driver](/start/choose-a-driver/) from the list below.
- Read the [concepts](/concepts/dsn/): the DSN, options, context, rows, values and errors.
- Watch the [showcase](/showcase/): real recordings of real runs.
- Try a driver on your machine with [dbrun](/concepts/dbrun/).
- See the source on [GitHub](https://github.com/xo/dbimp) and the API on [pkg.go.dev](https://pkg.go.dev/github.com/xo/dbimp).

## The drivers

::drivers{group="dbimp"}

## Sister drivers

Four more drivers follow the same conventions and live in [modules of their own](/concepts/family/).

::drivers{group="sister"}
