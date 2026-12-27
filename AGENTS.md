# Rules for agents working on dbimp-site

This repository is the website of dbimp, at `https://dbimp.xoxo.sh`. It is a
static site built with Astro and Starlight. Its pages are Markdown files in
this repository, and people edit them on the site with Sveltia CMS. This file
holds the rules that an agent can break without noticing. The reasons are in
the documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.
4. Never put a `Claude-Session:` line, or any other claude.ai session link or ID,
   in a commit message, a pull request, an issue, a release note or a comment.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                              | Document                                             |
| ----------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page                                        | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Making a terminal recording                                       | [docs/RECORDING.md](docs/RECORDING.md)               |
| Building and publishing the site, and making it easy to find      | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The plan of the pages, and the questions open for the maintainers | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                  | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                    | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills               | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                              | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. `public/admin/` is made by
   `scripts/prepare.mjs` from `cms/`. A file of `public/casts/` is made by
   `cmd/record` from the script of the same name in `recordings/`.
   `src/data/generated/drivers.json` and `dbimp-version` are made by
   `go run ./cmd/gen`, `dbrun.json` by `go run ./cmd/gen -dbmeta <dbmeta>`,
   and `releases.json` by `go run ./cmd/gen -releases`. They are committed.
   `src/data/generated/highlight.json` is made by each build and is not
   committed (D11). Change the source, then make the file again.

2. Facts about a driver come from the driver. Do not copy a DSN, an option, a
   type, an interface or a release name into a page by hand. The directives
   `::driver`, `::drivers` and `::kinds` write them from the generated data
   (D7). A fact that the generator cannot read is a BACKLOG item, and not a
   sentence that you invent.

3. A page is a `.md` file, never `.mdx`, so that the web editor can open it. A
   page imports no component. Anything that is more than Markdown is a
   directive. A directive has a plugin in `src/lib/` and an editor component in
   `cms/editor.js`. Add or change both in the same change (D4).

4. A field of a page is in two places: the schema in `src/content.config.ts`
   and the editor fields in `cms/fields/page.yml`. Change both in the same
   change. A new folder of pages also needs a group in the sidebar in
   `astro.config.mjs`, a file in `cms/collections/` and a group in
   `src/lib/twins.ts`.

5. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/check-dist.mjs` checks the built
   pages. The web editor at `/admin/` is the one exception (D6).

6. Every Go program that a page shows is in `tutorials/`, compiles, and runs
   where it needs no server. A program that needs a server reads its DSN from
   `<NAME>_DSN`. Its `expected.txt` is the real output of a run. Never write
   an `expected.txt` by hand.

7. Start a database for a recording only with `dbrun` from a checkout of
   `dbmeta`, with `DBMETA_OWNER_NAME=dbimp`. Never start a container by hand.
   Keep the running servers at eight or fewer, and stop what you started. If
   another owner started a server, do not stop it.

8. A recording script never holds a URL with a password, a token or a host
   name. It names the variables it needs in `needs:`, and the shell gets them
   in its environment. The recorder fails when a recording shows the value of
   one of them (D5).

9. Do not record on a machine whose tutorials use another release of dbimp
   than the one that the site documents. `recordings/dbimp-version` holds the
   version, and `cmd/record` stops when it differs from
   `src/data/generated/dbimp-version`.

10. The repository root holds four documents: `README.md`, `AGENTS.md`,
    `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under `docs/`
    (D1).

11. Do not draw a logo. The wordmark is the text "dbimp", and dbimp has no
    logo (D20). Do not name a maintainer in a page or a document.

12. Do not change `dbimp`, `dbmeta` or any sister repository from here. A fact
    that is missing there is a BACKLOG item.

13. Every page has its own title and description, a visible link to its
    Markdown twin, and a canonical address. `scripts/check-dist.mjs` fails on a
    page that lacks one (D9, D14).

## Before you finish

```sh
bash scripts/precommit.sh
```

The last line must be `PASS`. Then stage the change with `git add`. Do not
commit.
