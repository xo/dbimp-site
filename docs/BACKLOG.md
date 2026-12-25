# Backlog

Planned work. Each item is `W<n>`. Cite it by its number, and do not mix it with
the decision numbers `D<n>`. Add an item at the end. Move a finished item to
"Done" with the date.

## Open

- W1. `go run github.com/xo/dbmeta/test/cmd/dbrun@<tag>` fails because the
  `go.mod` of `dbmeta/test` has a `replace` line. Pages must tell a reader to
  clone dbmeta. Ask the dbmeta maintainers to publish a `dbrun` that `go run`
  can fetch, then simplify the "Try it with dbrun" section.
  Requested on 2026-12-14.
- W2. Facts that `cmd/gen` cannot read from the sister drivers. Ask for them in
  their READMEs or documents:
  - oracle has no one sentence summary in its package comment, no table of
    `database/sql/driver` interfaces, and no statement about transactions. The
    page leaves the transactions line out.
  - cassandra has no list of features in its README.
  - sqlite3wasm and duckdbwasm have a table of DSN keys in their READMEs, and
    `cmd/gen` does not read it yet. It reads the DSN from the example line.
  - The kind of each type is in the type table of odbc only.

  Requested on 2026-12-14.

- W3. The minimum release of each server. The documents of dbimp and the list
  of dbrun do not agree, so no page states one. Ask the dbimp maintainers to
  add it to each `docs/<PRODUCT>.md`.
  Requested on 2026-12-14.
- W6. Record `showcase/oracle`. Only this one is open. The program ran for real
  and has output in `expected.txt`. The recording needs the release
  `oracle-26ai`, a large container. On 2026-12-14 a stopped container of that
  name existed, and another session owned it (the owner name `oracle-python`).
  It was not started and not replaced (see W13). Record it when that container
  is free or gone. `showcase/cassandra` and `showcase/odbc` were recorded on
  2026-12-14.
- W9. The order of the products in `dbrun.json` follows the list of dbrun,
  except for Spanner, where the emulator comes first. The text for odbc is a
  special case in `src/lib/expand.mjs`. Ask dbmeta for a DSN of an ODBC
  driver in `dsn --json`.
  Requested on 2026-12-14.
- W10. Maintainer steps for being found (also in DEPLOY.md): Search Console and
  Bing verification by DNS, submit the sitemap, link from the README of
  `usql`, ask the sibling sites of `xoxo.sh` for a link, check the rules of
  awesome-go, announce on r/golang and Golang Weekly, and measure with Search
  Console, Bing and the server logs. The GitHub homepage of `xo/dbimp` is
  `https://dbimp.xoxo.sh`, and the README of `dbimp` links the site.
- W11. A logo for dbimp (D12), and then an `og.png` from it.
- W12. Hosting, DNS, headers and the sign-in service for `/admin/` (D10).
- W13. When dbrun started `oracle-26ai` for the tutorials, it replaced a stopped
  container that another session had made. That session may need to make it
  again.
  Requested on 2026-12-14.
- W14. Record a showcase of duckdbwasm. Add a page `/showcase/duckdb/` with a
  program in `tutorials/showcase/duckdb`, a recording, a link from the showcase
  index and a link from the page of the duckdbwasm driver, like the SQLite one.
- W18. Record every script again for dbimp v0.29.0. `recordings/dbimp-version`
  holds `v0.26.2`, and `src/data/generated/dbimp-version` holds `v0.29.0`, so
  `cmd/record` stops until the file is changed. Start the servers that the
  scripts need, write the new version to `recordings/dbimp-version`, and run
  `bash scripts/record.sh -all`. The recordings of `cassandra` and `odbc` ran
  with v0.26.2 of dbimp. The programs of `tutorials/` that need a server printed
  their `expected.txt` with v0.27.1.
- W20. The generator does not read the TLS keys `tls_ca`, `tls_server_name` and
  `tls_skip_verify` (D238 of dbimp), so the four pages hold them as a bullet of
  text. Ask the dbimp maintainers to put them in the package comment or the
  README row of each of the four drivers, then read them in `cmd/gen`.

## Done

- W24. Done 2026-12-25. The site follows cassandra v0.3.1, oracle v0.4.8 and
  duckdbwasm v0.3.3. The programs of cassandra and oracle, which need a server,
  did not run again. See W18.
- W23. Done 2026-12-25. The site follows dbimp v0.29.0. The page of cosmos says
  that the id is enough for a partition key on `/id`, and it names the catalog
  statements. The programs that need a server did not run again. See W18.
- W5. Done 2026-12-25. The page of each driver of dbimp says which port the
  driver uses if the DSN names none. `cmd/gen` reads it from the README of
  dbimp. The sister drivers have no such column.
- W4. Done 2026-12-25. The option tables show the whole comment of each option,
  and not only its first sentence. So a page says when a driver refuses an
  option. The notes about evidence, such as "(measured)", are left out.
- W22. Done 2026-12-25. The site follows dbimp v0.28.0, oracle v0.4.6 and odbc
  v0.4.3. The pages of cosmos, elasticsearch, opensearch and solr say how each
  driver writes. The descriptions say "driver" and not "Go driver". The programs
  that need a server did not run again. See W18.
- W19. Done 2026-12-25. `dbrun.json` comes from dbmeta v0.55.11.
- W21. Done 2026-12-25. The site follows sqlite3wasm v0.2.1 and duckdbwasm
  v0.3.2: `tutorials/go.mod`, the generated data, the two driver pages and the
  family page. `cmd/gen` now reads the list of features from their READMEs.
- W7. Done 2026-12-14. The programs of `drivers/dynamodb` and `drivers/cosmos`
  make what they need. The DynamoDB program makes a table with `CreateTable`,
  signed with `dbimp.SignV4`, and deletes it at the end. The Cosmos DB program
  makes the database and the container with the REST API, signed with the master
  key by the standard library, and deletes what it made. Both ran against
  dbrun (`dynamodb-3.3.2` and `cosmos-EN20261123`), and their `expected.txt`
  is the real output. The two pages say so.
- W8. Done 2026-12-14. The title of the Exasol page now says "over a WebSocket",
  and the description and the text say that Exasol takes JSON messages over a
  WebSocket and not HTTP.
- W15. Done 2026-12-14. The site follows dbimp v0.27.1: `tutorials/go.mod`, the
  generated data and the TLS keys on the pages of elasticsearch, opensearch,
  solr and arangodb. `cmd/gen` now writes "a maintainer" where an old release
  note names a person. See W18 and W20.
- W16. Done 2026-12-14. `package.json` pins pnpm 12.28.0 in `packageManager` and
  in `devEngines`. The lockfile changed only in its pnpm entries.
- W17. Done 2026-12-14. The homepage and the topics of `xo/duckdbwasm` are set
  on GitHub (checked with `gh repo view`).
