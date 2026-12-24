package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The sister drivers are drivers of the same family that sit outside the
// dbimp module (D14). Each has its own module, and its own documents, so a
// spec names where each fact is. The facts themselves are read from the files
// of the module that tutorials/go.mod pins, and never written here.

// sisterSpec says where the facts of one sister driver are.
type sisterSpec struct {
	Name, Database, Module string
	// DSNAnchor is the text of README.md just before the code block that holds
	// the form of the DSN. Empty means that the DSN is the example of the line
	// that opens the database.
	DSNAnchor string
	// Types is the table of types: the file, the first cells of its header
	// row, and the cell of each field, or -1 for a field that the table has
	// not got.
	TypesFile, TypesHeader   string
	Wire, Kind, GoType, Scan int
	Nullable                 int
	// InterfacesFiles hold the interface tables. A table with the header
	// "| Interface | State | Notes |" has one row for each interface. A table
	// with the header "| Type | Interfaces |" lists the interfaces of each
	// type.
	InterfacesFiles []string
	// Sources are the documents to link, as file names in the module.
	Sources []string
}

var sisters = []sisterSpec{
	{
		Name: "oracle", Database: "Oracle Database", Module: "github.com/xo/oracle",
		DSNAnchor: "A DSN is a URL whose scheme is `oracle`:",
		TypesFile: "docs/DESIGN.md", TypesHeader: "| Oracle | Go, for a scan into `*any` |",
		Wire: 0, Kind: -1, GoType: 1, Scan: 2, Nullable: -1,
		Sources: []string{"README.md", "docs/DESIGN.md"},
	},
	{
		Name: "cassandra", Database: "Apache Cassandra and ScyllaDB", Module: "github.com/xo/cassandra",
		DSNAnchor: "no other form:",
		TypesFile: "docs/CASSANDRA.md", TypesHeader: "",
		InterfacesFiles: []string{"docs/CASSANDRA.md"},
		Sources:         []string{"README.md", "docs/CASSANDRA.md"},
	},
	{
		Name: "odbc", Database: "Any database that has an ODBC driver", Module: "github.com/xo/odbc",
		TypesFile: "docs/decisions/D018-odbc-types-map-onto-the-dbimp-kinds.md", TypesHeader: "| ODBC type | Kind | Go type |",
		Wire: 0, Kind: 1, GoType: 2, Scan: -1, Nullable: -1,
		InterfacesFiles: []string{"docs/INTERFACES.md"},
		Sources:         []string{"README.md", "docs/INTERFACES.md", "docs/decisions/D018-odbc-types-map-onto-the-dbimp-kinds.md"},
	},
	{
		Name: "sqlite3wasm", Database: "SQLite, in pure Go", Module: "github.com/xo/sqlite3wasm",
		DSNAnchor: "so that a spelling mistake does not\ngo unseen. For example:",
		TypesFile: "docs/INTERFACES.md", TypesHeader: "| SQLite | Go |",
		Wire: 0, Kind: -1, GoType: 1, Scan: -1, Nullable: -1,
		InterfacesFiles: []string{"docs/INTERFACES.md"},
		Sources:         []string{"README.md", "docs/INTERFACES.md"},
	},
	{
		Name: "duckdbwasm", Database: "DuckDB, in pure Go", Module: "github.com/xo/duckdbwasm",
		DSNAnchor: "hold, such as `TimeZone`, fails too. For example:",
		TypesFile: "docs/INTERFACES.md", TypesHeader: "| DuckDB | Go |",
		Wire: 0, Kind: -1, GoType: 1, Scan: -1, Nullable: -1,
		InterfacesFiles: []string{"docs/INTERFACES.md"},
		Sources:         []string{"README.md", "docs/INTERFACES.md"},
	},
}

var (
	linkRef   = regexp.MustCompile(`\[([^\]]+)\]\[[^\]]*\]`)
	linkInl   = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	openLine  = regexp.MustCompile(`db, err := sql\.Open\("([a-z0-9]+)", "([^"]*)"\)`)
	codeBlock = regexp.MustCompile("(?s)```[a-z]*\n(.*?)```")
)

// readSister reads one sister driver from its module.
func readSister(mod module, s sisterSpec) (Driver, error) {
	d := Driver{
		Name: s.Name, Database: s.Database, Sister: true,
		Module: mod.Path, ModuleVersion: mod.Version, First: mod.Version,
	}
	readme, err := os.ReadFile(filepath.Join(mod.Dir, "README.md"))
	if err != nil {
		return d, fmt.Errorf("reading README.md: %w", err)
	}
	text := string(readme)
	if m := openLine.FindStringSubmatch(text); m != nil && m[1] == s.Name {
		d.Open = m[0]
		if s.DSNAnchor == "" {
			d.DSN = m[2]
		}
	} else {
		return d, fmt.Errorf("README.md has no line that opens the database %s", s.Name)
	}
	if s.DSNAnchor != "" {
		_, rest, ok := strings.Cut(text, s.DSNAnchor)
		if !ok {
			return d, fmt.Errorf("README.md has no %q", s.DSNAnchor)
		}
		m := codeBlock.FindStringSubmatch(rest)
		if m == nil {
			return d, fmt.Errorf("README.md has no code block after %q", s.DSNAnchor)
		}
		d.DSN = strings.TrimSpace(m[1])
	}
	fset := token.NewFileSet()
	entries, err := os.ReadDir(mod.Dir)
	if err != nil {
		return d, fmt.Errorf("reading the module directory: %w", err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.Contains(name, "_js") ||
			strings.HasSuffix(name, "_windows.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(mod.Dir, name), nil, parser.ParseComments)
		if err != nil {
			return d, fmt.Errorf("parsing %s: %w", name, err)
		}
		if f.Name.Name != s.Name {
			continue
		}
		files = append(files, f)
	}
	pkg, err := doc.NewFromFiles(fset, files, mod.Path)
	if err != nil {
		return d, fmt.Errorf("reading the documentation: %w", err)
	}
	if p := strings.TrimSpace(pkg.Doc); p != "" {
		d.Summary = cleanText(strings.Split(p, "\n\n")[0])
	} else {
		d.Summary = readmeAbout(text)
	}
	for _, t := range pkg.Types {
		if t.Name != "Option" {
			continue
		}
		for _, f := range t.Funcs {
			sig, err := signature(fset, f.Decl)
			if err != nil {
				return d, err
			}
			d.Options = append(d.Options, Option{Name: f.Name, Signature: sig, Doc: firstSentence(f.Doc)})
		}
	}
	d.Requirements = readmeRequirements(text)
	d.Features = readmeFeatures(text)
	if err := readSisterTables(mod, s, &d); err != nil {
		return d, err
	}
	d.Transactions = transactions(d.Interfaces)
	for _, f := range s.Sources {
		d.Sources = append(d.Sources, Source{
			Label: f,
			URL:   "https://github.com/" + strings.TrimPrefix(mod.Path, "github.com/") + "/blob/" + mod.Version + "/" + f,
		})
	}
	return d, nil
}

// readSisterTables reads the type table and the interface tables.
func readSisterTables(mod module, s sisterSpec, d *Driver) error {
	file, err := os.ReadFile(filepath.Join(mod.Dir, filepath.FromSlash(s.TypesFile)))
	if err != nil {
		return fmt.Errorf("reading %s: %w", s.TypesFile, err)
	}
	if s.TypesHeader == "" {
		// The document of the driver has the tables of dbimp (D7).
		if d.Types, err = parseTypes(string(file)); err != nil {
			return err
		}
	} else {
		rows, err := tableAfter(string(file), s.TypesHeader)
		if err != nil {
			return fmt.Errorf("reading the types of %s: %w", s.TypesFile, err)
		}
		get := func(r []string, i int) string {
			if i < 0 || i >= len(r) {
				return ""
			}
			return r[i]
		}
		for _, r := range rows {
			d.Types = append(d.Types, Type{
				Wire: plain(get(r, s.Wire)), Kind: get(r, s.Kind), Go: cleanText(plain(get(r, s.GoType))),
				Scan: plain(get(r, s.Scan)), Nullable: false,
			})
		}
	}
	for _, f := range s.InterfacesFiles {
		b, err := os.ReadFile(filepath.Join(mod.Dir, filepath.FromSlash(f)))
		if err != nil {
			return fmt.Errorf("reading %s: %w", f, err)
		}
		text := string(b)
		if strings.Contains(text, "<!-- dbimp:interfaces -->") {
			if d.Interfaces, err = parseInterfaces(text); err != nil {
				return err
			}
			continue
		}
		if strings.Contains(text, "| Interface | State | Notes |") {
			for rest := text; ; {
				i := strings.Index(rest, "| Interface | State | Notes |")
				if i < 0 {
					break
				}
				rows, err := tableAfter(rest[i:], "| Interface | State | Notes |")
				if err != nil {
					return err
				}
				for _, r := range rows {
					for name := range strings.SplitSeq(plain(r[0]), ", ") {
						d.Interfaces = append(d.Interfaces, Interface{
							Name: strings.TrimSpace(name), Implemented: r[1] == "implemented", Reason: cleanText(plain(r[2])),
						})
					}
				}
				rest = rest[i+10:]
			}
		} else if strings.Contains(text, "| Type | Interfaces |") {
			rows, err := tableAfter(text, "| Type | Interfaces |")
			if err != nil {
				return err
			}
			for _, r := range rows {
				for name := range strings.SplitSeq(plain(r[1]), ", ") {
					d.Interfaces = append(d.Interfaces, Interface{
						Name: strings.TrimSpace(name), Implemented: true, Reason: "The type " + plain(r[0]) + " implements it.",
					})
				}
			}
		}
	}
	return nil
}

// tableAfter returns the rows of the first Markdown table whose header row
// starts with header, without the header and the rule.
func tableAfter(text, header string) ([][]string, error) {
	_, rest, ok := strings.Cut(text, header)
	if !ok {
		return nil, fmt.Errorf("no table with the header %q", header)
	}
	var rows [][]string
	skipped := false
	for line := range strings.SplitSeq(rest, "\n") {
		line = strings.TrimSpace(line)
		if !skipped {
			// The rest of the header row, and then the rule.
			if strings.HasPrefix(line, "| ---") {
				skipped = true
			}
			continue
		}
		if !strings.HasPrefix(line, "|") {
			break
		}
		rows = append(rows, cells(line))
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("the table %q has no row", header)
	}
	return rows, nil
}

// section returns the text of the section of README.md whose heading line is
// heading, up to the next heading of the same or a higher level.
func section(text, heading string) string {
	_, rest, ok := strings.Cut(text, "\n"+heading+"\n")
	if !ok {
		return ""
	}
	level := len(heading) - len(strings.TrimLeft(heading, "#"))
	var out []string
	inFence := false
	for line := range strings.SplitSeq(rest, "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
		}
		if !inFence && strings.HasPrefix(line, "#") {
			n := len(line) - len(strings.TrimLeft(line, "#"))
			if n <= level {
				break
			}
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// plainLinks replaces the links of Markdown with their text.
func plainLinks(s string) string {
	return linkInl.ReplaceAllString(linkRef.ReplaceAllString(s, "$1"), "$1")
}

// readmeAbout returns the first paragraph of the section About.
func readmeAbout(text string) string {
	for _, h := range []string{"# About", "# oracle"} {
		if s := strings.TrimSpace(section(text, h)); s != "" {
			return cleanText(plainLinks(strings.Split(s, "\n\n")[0]))
		}
	}
	return ""
}

// readmeRequirements returns the first paragraph after the code block of the
// section about installing, which says what else the driver needs.
func readmeRequirements(text string) string {
	for _, h := range []string{"# Installing", "## Installation"} {
		s := section(text, h)
		if s == "" {
			continue
		}
		m := codeBlock.FindStringIndex(s)
		if m == nil {
			continue
		}
		after := strings.TrimSpace(s[m[1]:])
		if after == "" {
			return ""
		}
		return cleanText(plainLinks(strings.Split(after, "\n\n")[0]))
	}
	return ""
}

// readmeFeatures returns the items of the list in the section Features, which
// is a heading of the first or the second level.
func readmeFeatures(text string) []string {
	s := section(text, "# Features")
	if s == "" {
		s = section(text, "## Features")
	}
	var out []string
	for line := range strings.SplitSeq(s, "\n") {
		switch {
		case strings.HasPrefix(line, "- "):
			out = append(out, line[2:])
		case strings.HasPrefix(line, "  ") && len(out) > 0:
			out[len(out)-1] += " " + strings.TrimSpace(line)
		}
	}
	for i := range out {
		out[i] = cleanText(plainLinks(out[i]))
	}
	return out
}
