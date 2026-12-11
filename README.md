# dbimp-site

The website of [dbimp](https://github.com/xo/dbimp), at
`https://dbimp.xoxo.sh`. dbimp is a Go module of `database/sql` drivers for
databases that take queries over HTTP. This repository holds the pages, the
programs that the pages show, and the recordings of their runs.

It is a static site built with [Astro](https://astro.build) and
[Starlight](https://starlight.astro.build). The pages are Markdown. The facts of
each driver come from the driver itself, and the recordings are real runs of
the tutorial programs against test servers.

## Layout

| Path          | Holds                                                        |
| ------------- | ------------------------------------------------------------ |
| `src/content` | The pages, as Markdown                                       |
| `src/lib`     | The plugins of the directives and the Markdown twins         |
| `tutorials/`  | The Go programs that the pages show, a module of its own     |
| `recordings/` | The scripts of the terminal recordings                       |
| `cmd/gen`     | Reads the drivers and dbrun, and writes `src/data/generated` |
| `cmd/record`  | Records a script in a terminal                               |
| `highlight/`  | Colors the Go, SQL, shell and JSON of the pages with transit |
| `cms/`        | The settings of the web editor                               |
| `docs/`       | How to write, record, deploy and decide                      |

## Work on it

```sh
pnpm install
pnpm dev
bash scripts/precommit.sh
```

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. An agent reads
[AGENTS.md](AGENTS.md).

## License

See [LICENSE](LICENSE).
