---
title: Install a dbimp driver
description: Add a dbimp driver to a Go module with go get. Each driver is a package of one module, pure Go, standard library only, and needs no cgo.
sidebar:
  order: 1
---

dbimp is one Go module, `github.com/xo/dbimp`. Each driver is a package of that module. The package name is the name of the database, such as `clickhouse` or `rqlite`.

The release that this site documents is v0.26.2. Go 1.27 or later builds it. No driver needs cgo or a C library.

To add one driver to your module, name its package:

```sh
go get github.com/xo/dbimp/clickhouse
```

Go downloads the whole module, but your program links only the packages that it imports. The module depends on the standard library and on one package for decimals, `github.com/cockroachdb/apd/v3`. It has no other dependency.

## Register the driver

A driver registers one name with `database/sql` when you import its package for the side effect. The name is the name of the package.

```go
import (
	"database/sql"

	_ "github.com/xo/dbimp/clickhouse"
)

db, err := sql.Open("clickhouse", dsn)
```

The registered name is the only name. A driver has no alias. [The DSN](/concepts/dsn/) says how to write the second argument.

## The sister drivers

Five more drivers follow the same rules and live in modules of their own. Install them with their own `go get` line, which the page of each driver shows. [The dbimp family](/concepts/family/) says why they are separate.

## Next

Write [a first program](/start/first-program/), or [choose a driver](/start/choose-a-driver/).
