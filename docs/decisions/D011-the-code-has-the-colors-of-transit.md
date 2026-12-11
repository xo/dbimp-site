# D11. The code has the colors of transit

Status: Proposed.

The Go, SQL, shell and JSON blocks of the pages are colored by transit, in a Go program of its own in `highlight/`, so that transit stays out of the root `go.mod`. Each build collects the blocks, with the directives written as Markdown, and writes `highlight.json` with one entry for each block, keyed by language and a hash of the text. Other languages use Expressive Code with the same theme.
