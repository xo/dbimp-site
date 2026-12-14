# Recording

A recording is an asciicast v2 file in `public/casts/`, and a text file of the
same name that holds what it shows. `cmd/record` makes both from the script of
the same name in `recordings/`. Never edit a recording by hand, and never record
one with another program (D5).

## What a recording runs

A recording runs the programs of `tutorials/` in a real shell, with `go run`.
The script starts the shell in `tutorials/` with `cwd: tutorials`. The shell
has the variables that the script names in `needs`, such as `CLICKHOUSE_DSN`.
So the reader sees the same command that the page shows, and the real output.

## Make a recording

You need Go, CMake, Zig and a C compiler, and a test server for each variable in
`needs`. The recorder writes the output to a terminal of libghostty-vt, the
terminal of Ghostty as a library. `scripts/record.sh` builds libghostty-vt the
first time, from the version that `go.mod` pins, into
`~/.cache/dbimp-site/libghostty/`, and then runs the recorder.

Start the servers with dbrun, set the variables, and run the script by its name
in the repository root:

```sh
(cd ../dbmeta/test && DBMETA_OWNER_NAME=dbimp go run ./cmd/dbrun start clickhouse)
export CLICKHOUSE_DSN=$(cd ../dbmeta/test && go run ./cmd/dbrun dsn --json clickhouse-26.11 | jq -r '.[0].url')
bash scripts/record.sh first-program
```

`bash scripts/record.sh -all` makes every recording again. `go run ./cmd/record`
alone stops with an error, because the terminal of libghostty-vt is only in a
build with the build tag `ghostty`.

`recordings/dbimp-version` holds the version of dbimp that the recordings use.
The recorder stops when it differs from `src/data/generated/dbimp-version`.
For a new release, change the version in `tutorials/go.mod`, run `go run
./cmd/gen`, write the new version to `recordings/dbimp-version`, and record
every script again with `-all`.

The recorder fails when a recording shows the value of a variable of `needs`.
So a DSN with a password never reaches a file. Check the output of each script
before you stage it.

## Write a script

```yaml
title: A first program on ClickHouse
size: 100x20
cwd: tutorials
needs: [CLICKHOUSE_DSN]
steps:
  - sleep: 1s
  - type: go run ./start/first-program
  - wait: "$ "
  - sleep: 2s
```

| Key         | What it does                                                                                  |
| ----------- | --------------------------------------------------------------------------------------------- |
| `title`     | the title of the recording                                                                    |
| `size`      | the size of the terminal, as `COLSxROWS`. The default is `100x26`                             |
| `cwd`       | a folder of the repository where the shell starts. Empty means a new temporary home directory |
| `needs`     | the variables that the shell gets from the environment of the recorder                        |
| `files`     | files to write into the home directory first. `${NAME}` is the value of a variable of `needs` |
| `setup`     | commands to run with `sh -c` before the recording. They are not recorded                      |
| `steps`     | what to type, in order                                                                        |
| `keep`      | files of the home directory to copy to `public/charts/<name>/` after the recording            |
| `downloads` | files of the home directory to copy to `public/downloads/<name>/` after `setup`               |

Each step has one key: `type` types text and Enter, `keys` types text with no
Enter, `wait` waits for text on the screen for up to 20 seconds, `sleep` waits,
and `secret` types the value of a variable of `needs` at a prompt.

## Scripts and recordings that do not exist

A recording needs a server on the machine that records. The program
`showcase/oracle` ran against a real server and has output in `expected.txt`, but
it has no recording yet, because its container is large and another session
owned the stopped container of the release. Its page says so. A person who wants
one writes a script like the ones above and records it.

## The player

`src/scripts/cast.ts` plays a recording with ghostty-web. A page loads the
player only when it has a recording (D8). Each recording sits beside its text,
so a reader who does not play it can read the commands and the output.
