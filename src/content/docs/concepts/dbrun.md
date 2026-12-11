---
title: Run a database with dbrun
description: dbrun starts the test servers that dbimp drivers run against. See how to start a server, set the DSN variable and stop it, and what dbrun cannot start.
sidebar:
  order: 9
---

`dbrun` is a program in the `dbmeta` repository. It starts, stops and removes the databases that the xo projects test against. Each database is a container, and `dbrun` is the only thing that starts one. This site uses it for every recording, so you can repeat each run.

dbrun runs the test servers on a development machine. It is not a way to run a database in production.

## What you need

- Go, to run `dbrun` from a checkout.
- Podman or Docker, for the containers.
- `jq`, to read the DSN that dbrun prints.
- A checkout of `github.com/xo/dbmeta`. You run `dbrun` from its `test` folder. `go run` with a version does not work, because the module of `test` has a `replace` line.

## Start a server and run a program

```sh
git clone https://github.com/xo/dbmeta
cd dbmeta/test
export DBMETA_OWNER_NAME=dbimp
go run ./cmd/dbrun start clickhouse-26.11
export CLICKHOUSE_DSN=$(go run ./cmd/dbrun dsn --json clickhouse-26.11 | jq -r '.[0].url')
```

`DBMETA_OWNER_NAME` names who owns the server. `dbrun status` shows the name, so two people on one machine can tell their servers apart.

`dsn --json` prints the URL of the server as a list. The program takes the first entry. The URL that dbrun prints can have another scheme than the driver. The driver page says when you must change it.

Run the program of the driver page with that variable set. When you are done, stop and remove the server:

```sh
go run ./cmd/dbrun stop clickhouse-26.11
go run ./cmd/dbrun remove clickhouse-26.11
```

## Names and tiers

A release is named `<product>-<release>`, such as `rqlite-10.8.0`. `dbrun start rqlite` starts the newest release. `dbrun list <product>` prints the releases that your checkout holds, and `dbrun list all --json` prints everything.

Each release is in a tier. Tested releases run in CI on each push. Nightly releases run once a night. Verified releases run on a development machine before a release of a project. Staged releases are known to dbrun, and no model of dbmeta reads them yet. Each driver page names the tier of the release that it shows.

## Shared machines

A machine can hold many servers. Run `dbrun status` before you start one, keep the count of running servers at eight or fewer, and stop what you started. Never stop a server that another owner started.

## What dbrun cannot start

Hosted services have no container. These are Snowflake, Databricks, Athena, Cosmos DB, MaxCompute and Tablestore. For BigQuery and Cosmos DB, dbrun holds emulators, and for Spanner it holds an emulator that the driver can use. The page of each driver says what applies.

## Next

[The first program](/start/first-program/) uses a server that you started this way.
