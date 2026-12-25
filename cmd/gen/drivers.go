package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Data is the content of drivers.json.
type Data struct {
	// Module is the path of the module, and Version is the version that
	// tutorials/go.mod pins.
	Module  string `json:"module"`
	Version string `json:"version"`
	// License is the name of the license of the module, from its LICENSE file.
	License string `json:"license"`
	// Drivers are the drivers in the order of the table of README.md.
	Drivers []Driver `json:"drivers"`
	// Kinds are the kinds of type of docs/TYPES.md.
	Kinds []Kind `json:"kinds"`
}

// Driver is one driver of dbimp.
type Driver struct {
	// Name is the name that the driver registers with database/sql, and the
	// name of its package.
	Name string `json:"name"`
	// Database is the name of the database, or of the databases, as the table
	// of README.md gives it.
	Database string `json:"database"`
	// First is the release that first held the driver, such as v0.13.0.
	First string `json:"first"`
	// Summary is the first paragraph of the package comment, with the numbers
	// of decisions left out.
	Summary string `json:"summary"`
	// DSN is the form of the DSN, such as clickhouse://user:password@host:8123/database.
	DSN string `json:"dsn"`
	// Port is the port that the form names, or 0.
	Port int `json:"port,omitempty"`
	// DefaultPort is what the table of README.md says about the port of a DSN
	// that names none, such as "8123, or 8443 with TLS". It is empty when the
	// table has no such column.
	DefaultPort string `json:"defaultPort,omitempty"`
	// OldestTested is the oldest release of each server on which the driver
	// was tested, from the line "Oldest release tested: " of its document. It
	// is empty for a release of dbimp whose document has no such line.
	OldestTested string `json:"oldestTested,omitempty"`
	// Open is the line of the package comment that opens the database.
	Open string `json:"open"`
	// Options are the functions of the driver that return an Option.
	Options []Option `json:"options"`
	// Transactions is true when BeginTx starts a transaction, and null when
	// the sources do not say.
	Transactions *bool `json:"transactions"`
	// Sister is true for a driver of another module of the same family.
	Sister bool `json:"sister,omitempty"`
	// Module and ModuleVersion are the module of a sister driver, and the
	// version that tutorials/go.mod pins. A driver of dbimp is in the module
	// of the data.
	Module        string `json:"module,omitempty"`
	ModuleVersion string `json:"moduleVersion,omitempty"`
	// Requirements is what the README says that the driver needs.
	Requirements string `json:"requirements,omitempty"`
	// Features are the features that the README lists.
	Features []string `json:"features,omitempty"`
	// Sources are the documents that the facts come from.
	Sources []Source `json:"sources,omitempty"`
	// Types is the type table of the document of the driver.
	Types []Type `json:"types"`
	// Interfaces is the interface table of the document of the driver.
	Interfaces []Interface `json:"interfaces"`
}

// Source is a document that holds facts about a driver.
type Source struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Option is an option of a statement.
type Option struct {
	Name      string `json:"name"`
	Signature string `json:"signature"`
	// Doc is its comment, with the numbers of decisions and the notes about
	// evidence left out.
	Doc string `json:"doc"`
}

// Type is a row of the type table of a driver.
type Type struct {
	Wire     string `json:"wire"`
	Kind     string `json:"kind"`
	Go       string `json:"go"`
	Scan     string `json:"scan"`
	Database string `json:"database"`
	Nullable bool   `json:"nullable"`
}

// Interface is a row of the interface table of a driver.
type Interface struct {
	Name        string `json:"name"`
	Implemented bool   `json:"implemented"`
	Reason      string `json:"reason"`
}

// Kind is a row of the list of kinds of docs/TYPES.md.
type Kind struct {
	Name string `json:"name"`
	What string `json:"what"`
	Go   string `json:"go"`
}

// generateDrivers reads the module mod and returns the data of every driver.
func generateDrivers(mod module) (*Data, error) {
	readme, err := os.ReadFile(filepath.Join(mod.Dir, "README.md"))
	if err != nil {
		return nil, fmt.Errorf("reading README.md of dbimp: %w", err)
	}
	listed, err := parseDriverTable(string(readme))
	if err != nil {
		return nil, err
	}
	data := &Data{Module: mod.Path, Version: mod.Version, License: "MIT"}
	if licence, err := os.ReadFile(filepath.Join(mod.Dir, "LICENSE")); err != nil {
		return nil, fmt.Errorf("reading LICENSE of dbimp: %w", err)
	} else if !strings.Contains(string(licence), "MIT License") {
		return nil, fmt.Errorf("the LICENSE of dbimp is not the MIT License: say so in cmd/gen, and in the JSON-LD of the site")
	}
	for _, l := range listed {
		d, err := readDriver(mod, l)
		if err != nil {
			return nil, fmt.Errorf("reading the driver %s: %w", l.Name, err)
		}
		data.Drivers = append(data.Drivers, d)
	}
	types, err := os.ReadFile(filepath.Join(mod.Dir, "docs", "TYPES.md"))
	if err != nil {
		return nil, fmt.Errorf("reading docs/TYPES.md of dbimp: %w", err)
	}
	if data.Kinds, err = parseKinds(string(types)); err != nil {
		return nil, err
	}
	return data, nil
}

// listedDriver is a row of the table of drivers in README.md.
type listedDriver struct {
	Name, Database, First, DefaultPort string
}

var driverRow = regexp.MustCompile("^\\| \\[`([a-z0-9]+)`\\]\\([^)]*\\) \\| ([^|]+) \\| \\[`(v[0-9.]+)`\\]\\([^)]*\\) \\|(?: ([^|]+) \\|)?$")

// parseDriverTable returns the rows of the table of drivers in README.md, in
// order.
func parseDriverTable(readme string) ([]listedDriver, error) {
	var out []listedDriver
	for line := range strings.SplitSeq(readme, "\n") {
		if m := driverRow.FindStringSubmatch(line); m != nil {
			out = append(out, listedDriver{Name: m[1], Database: strings.TrimSpace(m[2]), First: m[3], DefaultPort: strings.TrimSpace(m[4])})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("README.md of dbimp has no table of drivers that cmd/gen can read")
	}
	return out, nil
}

var oldestLine = regexp.MustCompile(`(?m)^Oldest release tested: (.+)$`)

// oldestTested returns what the document of a driver says after "Oldest
// release tested: ", or an empty string if it has no such line.
func oldestTested(text string) string {
	if m := oldestLine.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// readDriver reads the package and the document of one driver.
func readDriver(mod module, l listedDriver) (Driver, error) {
	d := Driver{Name: l.Name, Database: l.Database, First: l.First, DefaultPort: l.DefaultPort}
	fset := token.NewFileSet()
	dir := filepath.Join(mod.Dir, l.Name)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return d, fmt.Errorf("reading the package directory: %w", err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return d, fmt.Errorf("parsing %s: %w", name, err)
		}
		files = append(files, f)
	}
	pkg, err := doc.NewFromFiles(fset, files, mod.Path+"/"+l.Name)
	if err != nil {
		return d, fmt.Errorf("reading the documentation: %w", err)
	}
	if d.Summary, d.DSN, d.Open, err = parsePackageDoc(l.Name, pkg.Doc); err != nil {
		return d, err
	}
	d.Port = portOf(d.DSN)
	for _, t := range pkg.Types {
		if t.Name != "Option" {
			continue
		}
		for _, f := range t.Funcs {
			sig, err := signature(fset, f.Decl)
			if err != nil {
				return d, err
			}
			d.Options = append(d.Options, Option{Name: f.Name, Signature: sig, Doc: optionDoc(f.Doc)})
		}
	}
	text, err := os.ReadFile(filepath.Join(mod.Dir, "docs", strings.ToUpper(l.Name)+".md"))
	if err != nil {
		return d, fmt.Errorf("reading the document of the driver: %w", err)
	}
	if d.Types, err = parseTypes(string(text)); err != nil {
		return d, err
	}
	if d.Interfaces, err = parseInterfaces(string(text)); err != nil {
		return d, err
	}
	d.OldestTested = oldestTested(string(text))
	d.Transactions = transactions(d.Interfaces)
	d.Module = mod.Path
	d.ModuleVersion = mod.Version
	return d, nil
}

var (
	decisionRef = regexp.MustCompile(`\s*\(D\d+(?:(?:,| and| to)\s+D\d+)*\)`)
	evidence    = regexp.MustCompile(`\s*\((?:(?:not )?measured|recorded|D\d+|docs/)\b[^)]*\)`)
	spaces      = regexp.MustCompile(`\s+`)
	dsnForm     = regexp.MustCompile(`(?s)takes a DSN of the form (.+?)(?:\s+\(D\d+\)|\.(?:\s|$))`)
	portInForm  = regexp.MustCompile(`@[^/?:]*:(\d+)`)
)

// parsePackageDoc returns the summary, the form of the DSN and the line that
// opens the database from the package comment of a driver.
func parsePackageDoc(name, text string) (summary, dsn, open string, err error) {
	paragraphs := strings.Split(strings.TrimSpace(text), "\n\n")
	summary = cleanText(paragraphs[0])
	m := dsnForm.FindStringSubmatch(spaces.ReplaceAllString(paragraphs[0], " "))
	if m == nil {
		return "", "", "", fmt.Errorf("the package comment of %s has no \"takes a DSN of the form\"", name)
	}
	dsn = strings.TrimSpace(m[1])
	for line := range strings.SplitSeq(text, "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "db, err := sql.Open(") {
			open = t
			break
		}
	}
	return summary, dsn, open, nil
}

// cleanText joins the lines of text, and leaves out the numbers of decisions.
func cleanText(text string) string {
	text = spaces.ReplaceAllString(text, " ")
	return strings.TrimSpace(decisionRef.ReplaceAllString(text, ""))
}

// portOf returns the port that a form of DSN names, or 0.
func portOf(dsn string) int {
	if m := portInForm.FindStringSubmatch(dsn); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// optionDoc returns the comment of an option as one line. It leaves out the
// numbers of decisions, and the notes that say how a fact was measured or where
// it was recorded, which mean nothing to a reader of a page.
func optionDoc(text string) string {
	return evidence.ReplaceAllString(cleanText(text), "")
}

// signature returns the declaration of a function with no body.
func signature(fset *token.FileSet, decl *ast.FuncDecl) (string, error) {
	cp := *decl
	cp.Body, cp.Doc = nil, nil
	var sb strings.Builder
	if err := format.Node(&sb, fset, &cp); err != nil {
		return "", fmt.Errorf("printing %s: %w", decl.Name.Name, err)
	}
	return strings.TrimPrefix(sb.String(), "func "), nil
}

// table returns the rows of the Markdown table between the markers
// <!-- dbimp:name --> and <!-- /dbimp:name -->, without the header and the
// rule. Each row is its cells.
func table(text, name string) ([][]string, error) {
	_, rest, ok := strings.Cut(text, "<!-- dbimp:"+name+" -->")
	if !ok {
		return nil, fmt.Errorf("no marker dbimp:%s", name)
	}
	body, _, ok := strings.Cut(rest, "<!-- /dbimp:"+name+" -->")
	if !ok {
		return nil, fmt.Errorf("no marker /dbimp:%s", name)
	}
	var rows [][]string
	for line := range strings.SplitSeq(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		rows = append(rows, cells(line))
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("the table dbimp:%s has no row", name)
	}
	return rows[2:], nil
}

// cells splits a row of a Markdown table at each | that is not escaped and not
// inside backticks.
func cells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	var out []string
	var cur strings.Builder
	inCode := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case c == '`':
			inCode = !inCode
			cur.WriteByte(c)
		case c == '|' && !inCode:
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	return append(out, strings.TrimSpace(cur.String()))
}

// plain returns a cell without the backticks that wrap its code.
func plain(cell string) string {
	return strings.ReplaceAll(cell, "`", "")
}

// parseTypes returns the type table of a document of a driver.
func parseTypes(text string) ([]Type, error) {
	rows, err := table(text, "types")
	if err != nil {
		return nil, err
	}
	var out []Type
	for _, r := range rows {
		if len(r) != 6 {
			return nil, fmt.Errorf("a row of the type table has %d cells, want 6: %v", len(r), r)
		}
		out = append(out, Type{
			Wire: plain(r[0]), Kind: r[1], Go: cleanText(plain(r[2])), Scan: plain(r[3]),
			Database: plain(r[4]), Nullable: r[5] == "yes",
		})
	}
	return out, nil
}

// parseInterfaces returns the interface table of a document of a driver.
func parseInterfaces(text string) ([]Interface, error) {
	rows, err := table(text, "interfaces")
	if err != nil {
		return nil, err
	}
	var out []Interface
	for _, r := range rows {
		if len(r) != 3 {
			return nil, fmt.Errorf("a row of the interface table has %d cells, want 3: %v", len(r), r)
		}
		out = append(out, Interface{Name: plain(r[0]), Implemented: r[1] == "yes", Reason: cleanText(r[2])})
	}
	return out, nil
}

// transactions reports whether the row of ConnBeginTx says that the driver
// starts a transaction. A driver that implements the interface to fail with
// ErrNotSupported has none.
func transactions(rows []Interface) *bool {
	i := slices.IndexFunc(rows, func(r Interface) bool { return r.Name == "driver.ConnBeginTx" })
	if i < 0 {
		return nil
	}
	r := rows[i]
	ok := r.Implemented && !strings.Contains(r.Reason, "ErrNotSupported")
	return &ok
}

// parseKinds returns the list of kinds of docs/TYPES.md.
func parseKinds(text string) ([]Kind, error) {
	rows, err := table(text, "kinds")
	if err != nil {
		return nil, fmt.Errorf("reading the kinds of docs/TYPES.md: %w", err)
	}
	var out []Kind
	for _, r := range rows {
		if len(r) != 3 {
			return nil, fmt.Errorf("a row of the kinds has %d cells, want 3: %v", len(r), r)
		}
		out = append(out, Kind{Name: r[0], What: cleanText(plain(r[1])), Go: cleanText(r[2])})
	}
	return out, nil
}
