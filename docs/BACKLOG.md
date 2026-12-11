# Backlog

Planned work. Each item is `W<n>`. Cite it by its number, and do not mix it with
the decision numbers `D<n>`. Add an item at the end. Move a finished item to
"Done" with the date.

## Open

- W1. `go run github.com/xo/dbmeta/test/cmd/dbrun@<tag>` fails because the
  `go.mod` of `dbmeta/test` has a `replace` line. Pages must tell a reader to
  clone dbmeta. Ask the dbmeta maintainers to publish a `dbrun` that `go run`
  can fetch, then simplify the "Try it with dbrun" section.
- W2. Facts that `cmd/gen` cannot read from the sister drivers. Ask for them in
  their READMEs or documents:
  - oracle has no one sentence summary in its package comment, no table of
    `database/sql/driver` interfaces, and no statement about transactions. The
    page leaves the transactions line out.
  - cassandra and odbc have no list of features in their READMEs.
  - sqlite3wasm has no table of interfaces and no list of features, and its DSN
    is read from one example line.
  - The kind of each type is in the type table of odbc only.
- W3. The minimum release of each server. The documents of dbimp and the list
  of dbrun do not agree, so no page states one. Ask the dbimp maintainers to
  add it to each `docs/<PRODUCT>.md`.
- W4. The meaning of some options (`WithLevel` and `WithFreshness` of rqlite,
  `WithEngine` of pinot, `WithSource` of trino, `WithAutoLimit` of drill) is
  not in the package comments. The option tables show only the signatures.
- W5. The ports of the hosted drivers and of influxdb, libsql, dynamodb and the
  sisters are empty in `drivers.json`, because the README rows have none.
- W6. Record `showcase/oracle`, `showcase/cassandra` and `showcase/odbc`. The
  programs ran for real. A recording needs a large container or an ODBC driver
  manager.
- W7. The programs of `drivers/dynamodb` and `drivers/cosmos` did not run. DynamoDB
  needs a table, and Cosmos DB needs a database and a container, and each takes
  a signed call that the program does not make. Write a setup step for each.
- W8. The title of the Exasol page says "over HTTP", and Exasol uses JSON
  messages over a WebSocket. Decide whether to change the title.
- W9. The order of the products in `dbrun.json` follows the list of dbrun,
  except for Spanner, where the emulator comes first. The text for odbc is a
  special case in `src/lib/expand.mjs`. Ask dbmeta for a DSN of an ODBC
  driver in `dsn --json`.
- W10. Maintainer steps for being found (also in DEPLOY.md): Search Console and
  Bing verification by DNS, submit the sitemap, set the GitHub homepage of
  `xo/dbimp`, link from the READMEs of `dbimp` and `usql`, ask the sibling
  sites of `xoxo.sh` for a link, check the rules of awesome-go, announce on
  r/golang and Golang Weekly, and measure with Search Console, Bing and the
  server logs.
- W11. A logo for dbimp (D12), and then an `og.png` from it.
- W12. Hosting, DNS, headers and the sign-in service for `/admin/` (D10).
- W13. When dbrun started `oracle-26ai` for the tutorials, it replaced a stopped
  container that another session had made. That session may need to make it
  again.

## Done

Nothing yet.
