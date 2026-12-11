# Contributing to dbimp-site

This repository is the website of [dbimp](https://github.com/xo/dbimp). A page
is a Markdown file. A person with write access can change a page in the web
editor at `https://dbimp.xoxo.sh/admin/`, or with a commit. Any other person
suggests a change, or reports a fault in a page, in the
[discussions](https://github.com/xo/dbimp-site/discussions) of this repository
(D15).

## Set up

You need Go 1.27, Node 26 and pnpm 12. The site uses pnpm only.

```sh
pnpm install
```

## Run the site

```sh
pnpm dev
```

`pnpm dev` and `pnpm build` first run `scripts/prepare.mjs`, which makes the web
editor and the colors of the code blocks.

## Check a change

```sh
bash scripts/precommit.sh
```

The script formats and checks the Go code, runs the tests, checks the format
of the files, builds the site and checks the built pages. A change is ready
when the last line is `PASS`.

## Change the facts of a driver

The facts come from the modules that `tutorials/go.mod` pins. To move to a new
release, change the version there, and run:

```sh
go -C tutorials get github.com/xo/dbimp@<version>
go run ./cmd/gen
go run ./cmd/gen -dbmeta ../dbmeta
go run ./cmd/gen -releases
```

Then read the diff of `src/data/generated/` and run the check.

## Agent skills

The skills in `.agents/skills/` and `.claude/skills/` are `simple-english` and
`go-pedantry`. `skills-lock.json` holds their hashes. An agent loads
`simple-english` before it writes text, and `go-pedantry` before it writes Go.
See [AGENTS.md](AGENTS.md) for all the rules.
