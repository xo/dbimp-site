---
title: ODBC Go driver (database/sql, no cgo)
description: ODBC Go driver for database/sql with no cgo. It loads the ODBC driver manager at run time with purego. DSN, types, options and a program that runs.
---
ODBC is a standard way for a program to talk to a database. The `odbc` driver is a `database/sql` driver for it, and the Go code needs no cgo and no C compiler. It registers the one name `odbc`. It is a sister of dbimp, in the separate module `github.com/xo/odbc`, and it follows the conventions of [the dbimp family](/concepts/family/). It loads the ODBC driver manager of the machine at run time with `purego`. So the machine must have a driver manager and the ODBC driver of your database.

::driver{name="odbc" part="start"}

## A working program

The program reads the DSN from the environment variable `ODBC_DSN` and opens it with the name `odbc`. It sends a statement through the driver manager and prints the rows.

::program{name="drivers/odbc"}

::driver{name="odbc" part="try"}

::driver{name="odbc" part="reference"}

## What is special about Any database that has an ODBC driver

- The driver manager is `odbc32.dll` on Windows, `unixODBC` or `iODBC` on macOS, and `unixODBC` on Linux. CI tests the driver on all three systems against PostgreSQL, MariaDB, MySQL, SQL Server, SQLite and DuckDB.
- The DSN is a URL with the scheme `odbc+<driver>`. Write the driver name as the driver manager knows it, with a plus sign for each space. An ODBC connection string, such as `DRIVER={SQLite3};Database=/tmp/a.db`, works too. Call `odbc.Drivers` to list the names that the manager knows.
- Every key that the driver does not read goes on to the ODBC driver of your database. The keys `driver`, `manager` and `wchar` configure this driver.
- The driver calls the wide functions of ODBC, so it needs the Unicode form of an ODBC driver.
- Placeholders are `?`. A timestamp has no zone in ODBC, so it is a `dbimp.LocalDateTime`. The field `Config.Location` gives a `time.Time` in a location instead.
- ODBC has no call for the id of an insert. `LastInsertId` fails unless the statement has the option `odbc.WithLastInsertID(true)`.
- The error `*odbc.Error` has the methods `AuthenticationRefused` and `ErrVerbose`, which `usql` calls.
- Use the option `WithFetchSize` to read a large result in blocks, and `WithMaxRows` to limit it.

## Related drivers

- [SQLite in pure Go](/sisters/sqlite3wasm/): SQLite inside the program, with no driver manager.
- [Oracle Database](/sisters/oracle/): a direct driver for one database.
- [Apache Phoenix and Calcite Avatica](/drivers/avatica/): another layer in front of other databases.

Next: [SQLite in pure Go](/sisters/sqlite3wasm/)
