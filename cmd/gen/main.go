// Command gen writes the data files of the site from their sources, which
// the site never copies by hand (D7):
//
//	go run ./cmd/gen            # src/data/generated/drivers.json, from dbimp
//	go run ./cmd/gen -releases  # src/data/generated/releases.json, from GitHub
//	go run ./cmd/gen -dbmeta DIR  # src/data/generated/dbrun.json, from a checkout of dbmeta
//
// drivers.json also holds the five sister drivers, which are separate modules
// that tutorials/go.mod pins: github.com/xo/oracle, cassandra, odbc,
// sqlite3wasm and duckdbwasm. dbrun.json holds the releases that dbrun starts
// for each driver.
// drivers.json holds the facts about each driver: its name, its DSN, its
// options, its types and the interfaces of database/sql that it implements.
// They come from the Go module github.com/xo/dbimp at the version that
// tutorials/go.mod pins: the package comment and the functions of each driver
// package, the document docs/<PRODUCT>.md of each driver, the table of its
// drivers in README.md and the list of kinds in docs/TYPES.md. A change of the
// pinned version changes the file, and the test of this command fails until
// the file is made again. releases.json holds the releases of dbimp on GitHub.
// Both files are committed. See docs/CONTENT.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The files that the command writes, from the root of the repository.
const (
	driversFile = "src/data/generated/drivers.json"
	versionFile = "src/data/generated/dbimp-version"
)

func main() {
	releases := flag.Bool("releases", false, "write releases.json from the releases of dbimp on GitHub")
	dbmeta := flag.String("dbmeta", "", "write dbrun.json from the checkout of github.com/xo/dbmeta in this directory")
	flag.Parse()
	ctx := context.Background()
	if *dbmeta != "" {
		if err := runDbrun(ctx, *dbmeta); err != nil {
			fmt.Fprintln(os.Stderr, "gen:", err)
			os.Exit(1)
		}
		return
	}
	if err := run(ctx, *releases); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, releases bool) error {
	if releases {
		buf, err := generateReleases(ctx)
		if err != nil {
			return err
		}
		return write(releasesFile, buf)
	}
	mod, err := findModule(ctx, "github.com/xo/dbimp")
	if err != nil {
		return err
	}
	data, err := generateDrivers(mod)
	if err != nil {
		return err
	}
	for _, spec := range sisters {
		sm, err := findModule(ctx, spec.Module)
		if err != nil {
			return err
		}
		d, err := readSister(sm, spec)
		if err != nil {
			return fmt.Errorf("reading the sister driver %s: %w", spec.Name, err)
		}
		data.Drivers = append(data.Drivers, d)
	}
	buf, err := encode(data)
	if err != nil {
		return err
	}
	if err := write(driversFile, buf); err != nil {
		return err
	}
	return write(versionFile, []byte(mod.Version+"\n"))
}

// write writes buf to the file at path, and says so.
func write(path string, buf []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("making the directory of %s: %w", path, err)
	}
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	fmt.Println("wrote", path)
	return nil
}

// module is the Go module of dbimp that tutorials/go.mod pins.
type module struct {
	Path    string
	Version string
	// Dir is the directory of the module in the module cache.
	Dir string
}

// findModule asks the go command for the module of dbimp, and downloads it
// when the module cache has not got it.
func findModule(ctx context.Context, path string) (module, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-m", "-json", path)
	cmd.Dir = "tutorials"
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return module{}, fmt.Errorf("finding %s in tutorials/go.mod: %w: %s", path, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return module{}, fmt.Errorf("finding %s in tutorials/go.mod: %w", path, err)
	}
	var mod module
	if err := json.Unmarshal(out, &mod); err != nil {
		return module{}, fmt.Errorf("reading the module %s: %w", path, err)
	}
	if mod.Dir == "" {
		return module{}, fmt.Errorf("the module cache has no copy of %s: run go mod download in tutorials/", path)
	}
	return mod, nil
}

// encode returns the JSON of v, indented with four spaces, as the other JSON
// files of the repository are.
func encode(v any) ([]byte, error) {
	var sb strings.Builder
	enc := json.NewEncoder(&sb)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("encoding the data: %w", err)
	}
	return []byte(sb.String()), nil
}
