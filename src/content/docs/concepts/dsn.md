---
title: The DSN of a dbimp driver
description: Every dbimp driver reads its DSN as a standard URL whose scheme is the driver name. Learn the form, the keys of the query, and the checks that stop a typo.
sidebar:
  order: 1
---

The DSN is the second argument of `sql.Open`. In dbimp it is a URL. The scheme is the name that the driver registered, so the string names the driver twice, once as the first argument and once as the scheme.

```text
clickhouse://analyst:secret@db.example.com:8443/sales?tls=true
```

Each part has one meaning. The user and the password are the credentials. The host and the port say where the server is. The path names a database, or a schema, or a collection, and each driver page says which. The query holds keys that change how the driver connects.

## Parsed with net/url

A driver parses the DSN with `net/url`. It has no private form and no key that a person must remember from an older driver. A password that holds a special character must be escaped as a URL needs it. `url.UserPassword` does that for you when a program builds the DSN.

## Unknown keys fail

A driver refuses a key that it does not know. A typo then fails at once, and not silently. The same holds for a scheme that is not the name of the driver. The program below shows both for ClickHouse, without a server.

::program{name="concepts/dsn"}

## Settings come in, never out of a file

A driver reads no configuration file and no environment variable. Everything that it needs comes in the DSN or through a `driver.Connector` that your code builds, so two programs in one process cannot change each other. [Connectors and options](/concepts/connector/) shows the second way.

## Next

Each [driver page](/start/choose-a-driver/) lists the form of its DSN and the keys that it knows. [Options per statement](/concepts/options/) covers what a key cannot do, which is to change one query.
