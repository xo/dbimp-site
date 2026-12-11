# Plan

The site has six groups of pages. This file lists them and ends with the
questions that the maintainers have not answered yet.

## The pages

- Home: one paragraph, a short example, a list of links and the grid of drivers.
- Get started: install, a first program, how to choose a driver.
- Concepts: the DSN, connectors, options per statement, context, rows, values,
  errors, transactions, the xo tools, dbrun and the family.
- Drivers: one page for each of the 28 drivers of dbimp.
- Sister drivers: oracle, cassandra, odbc, sqlite3wasm and duckdbwasm.
- Showcase: recordings and text of real runs.
- Project: about, release notes, for agents, edit this site, FAQ.

Every driver page has the same sections: install and import, the DSN, a
program, "Try it with dbrun", options, types, features, and related drivers.

## Open questions

These are open. Do not decide them. Ask a maintainer.

1. Which logo does dbimp want? The site uses the text "dbimp" (D12).
2. Which service signs editors in to GitHub for `/admin/`, and where does it
   run?
3. Which host serves the site, and who sets its headers? D10 says another
   session does it.
4. Does `usql` want a link to this site in its drivers page?
5. Should the pages for Oracle, Cassandra and ODBC get a recording? It needs a
   large container or an ODBC driver manager on the machine that records.
6. Should the site name a minimum server release for each driver? The documents
   of dbimp and the list of dbrun do not agree on one.
