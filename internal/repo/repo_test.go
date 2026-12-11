// Package repo holds the tests of the repository itself: the files that D1
// requires, the decision index, the pages of the drivers, and the recordings
// and programs that the pages name.
package repo

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// root is the repository root, from the directory of this package.
var root = filepath.Join("..", "..")

// TestClaudeImportsAgents checks that CLAUDE.md holds only the import of
// AGENTS.md, so that every agent reads the same rules. See D1.
func TestClaudeImportsAgents(t *testing.T) {
	t.Parallel()
	if got := strings.TrimSpace(readFile(t, "CLAUDE.md")); got != "@AGENTS.md" {
		t.Errorf("CLAUDE.md holds %q, and must hold only @AGENTS.md. Put the rules in AGENTS.md", got)
	}
}

// TestTheRootHoldsFourDocuments checks that the only Markdown files in the
// root are the four that D1 names.
func TestTheRootHoldsFourDocuments(t *testing.T) {
	t.Parallel()
	want := []string{"AGENTS.md", "CLAUDE.md", "CONTRIBUTING.md", "README.md"}
	matches, err := filepath.Glob(filepath.Join(root, "*.md"))
	if err != nil {
		t.Fatalf("listing the root: %v", err)
	}
	got := make([]string, 0, len(matches))
	for _, m := range matches {
		got = append(got, filepath.Base(m))
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("the root holds %v, want %v. Put other documents in docs/", got, want)
	}
}

// TestTheDecisionIndexIsComplete checks that each decision file has a row in
// the index with the same status, and each row names a file.
func TestTheDecisionIndexIsComplete(t *testing.T) {
	t.Parallel()
	index := readFile(t, "docs/decisions/README.md")
	row := regexp.MustCompile(`(?m)^\| \[D(\d+)\]\((D\d{3}-[a-z0-9-]+\.md)\) +\| (.+?) +\| (.+?) +\|$`)
	rows := map[string][2]string{}
	for _, m := range row.FindAllStringSubmatch(index, -1) {
		rows[m[2]] = [2]string{m[3], m[4]}
	}
	files, err := filepath.Glob(filepath.Join(root, "docs", "decisions", "D*.md"))
	if err != nil {
		t.Fatalf("listing the decisions: %v", err)
	}
	if len(files) != len(rows) {
		t.Errorf("%d decision files and %d rows in the index", len(files), len(rows))
	}
	for _, f := range files {
		name := filepath.Base(f)
		r, ok := rows[name]
		if !ok {
			t.Errorf("%s has no row in docs/decisions/README.md", name)
			continue
		}
		text := readFile(t, "docs/decisions/"+name)
		first, _, _ := strings.Cut(text, "\n")
		if !strings.HasSuffix(first, ". "+r[0]) {
			t.Errorf("%s opens with %q, and the index says %q", name, first, r[0])
		}
		if !strings.Contains(text, "\nStatus: "+r[1]+".\n") {
			t.Errorf("%s has another status than %q", name, r[1])
		}
	}
}

// generated is the part of drivers.json that the tests read.
type generated struct {
	Drivers []struct {
		Name   string `json:"name"`
		Sister bool   `json:"sister"`
	} `json:"drivers"`
}

// TestEveryDriverHasAPageAndAProgram checks that each driver of drivers.json
// has a page in its group and a program in tutorials/drivers.
func TestEveryDriverHasAPageAndAProgram(t *testing.T) {
	t.Parallel()
	var g generated
	if err := json.Unmarshal([]byte(readFile(t, "src/data/generated/drivers.json")), &g); err != nil {
		t.Fatalf("reading drivers.json: %v", err)
	}
	if len(g.Drivers) < 32 {
		t.Errorf("drivers.json has %d drivers, want at least 32", len(g.Drivers))
	}
	for _, d := range g.Drivers {
		group := "drivers"
		if d.Sister {
			group = "sisters"
		}
		page := readFile(t, "src/content/docs/"+group+"/"+d.Name+".md")
		for _, want := range []string{
			`::driver{name="` + d.Name + `" part="start"}`,
			`::driver{name="` + d.Name + `" part="try"}`,
			`::driver{name="` + d.Name + `" part="reference"}`,
			`::program{name="drivers/` + d.Name + `"}`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("the page of %s lacks %s", d.Name, want)
			}
		}
		if _, err := os.Stat(filepath.Join(root, "tutorials", "drivers", d.Name, "main.go")); err != nil {
			t.Errorf("the driver %s has no program: %v", d.Name, err)
		}
	}
}

var frontmatter = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)

// TestEveryPageHasItsOwnTitleAndDescription checks the front matter of the
// pages: both fields exist, the description has at most 160 characters, and no
// two pages share a title or a description. The check of the built pages does
// the same for the HTML, and this test fails earlier.
func TestEveryPageHasItsOwnTitleAndDescription(t *testing.T) {
	t.Parallel()
	titles, descriptions := map[string]string{}, map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, "src", "content", "docs"), func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".md") {
			t.Errorf("%s is not a .md file. A page is never .mdx", path)
			return nil
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		m := frontmatter.FindSubmatch(buf)
		if m == nil {
			t.Errorf("%s has no front matter", path)
			return nil
		}
		field := func(name string) string {
			for line := range strings.SplitSeq(string(m[1]), "\n") {
				if v, ok := strings.CutPrefix(line, name+": "); ok {
					return strings.TrimSpace(v)
				}
			}
			return ""
		}
		title, desc := field("title"), field("description")
		if title == "" || desc == "" {
			t.Errorf("%s needs a title and a description", path)
		}
		if len(desc) > 160 {
			t.Errorf("%s: the description has %d characters, want at most 160", path, len(desc))
		}
		if other, ok := titles[title]; ok {
			t.Errorf("%s and %s have the same title", path, other)
		}
		if other, ok := descriptions[desc]; ok {
			t.Errorf("%s and %s have the same description", path, other)
		}
		titles[title], descriptions[desc] = path, path
		return nil
	})
	if err != nil {
		t.Fatalf("walking the pages: %v", err)
	}
}

var castDirective = regexp.MustCompile(`(?m)^::cast\[[^\]]*\]\{name="([a-z0-9-]+)"`)

// TestEveryRecordingIsUsedAndHasItsFiles checks that each recording that a
// page names has a script, a cast and a text, and that no cast is unused.
func TestEveryRecordingIsUsedAndHasItsFiles(t *testing.T) {
	t.Parallel()
	used := map[string]bool{}
	err := filepath.WalkDir(filepath.Join(root, "src", "content", "docs"), func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range castDirective.FindAllStringSubmatch(string(buf), -1) {
			used[m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the pages: %v", err)
	}
	for name := range used {
		for _, f := range []string{"recordings/" + name + ".yml", "public/casts/" + name + ".cast", "public/casts/" + name + ".txt"} {
			if _, err := os.Stat(filepath.Join(root, f)); err != nil {
				t.Errorf("the recording %s lacks %s: %v", name, f, err)
			}
		}
	}
	casts, err := filepath.Glob(filepath.Join(root, "public", "casts", "*.cast"))
	if err != nil {
		t.Fatalf("listing the casts: %v", err)
	}
	for _, c := range casts {
		if name := strings.TrimSuffix(filepath.Base(c), ".cast"); !used[name] {
			t.Errorf("the recording %s is not on any page", name)
		}
	}
}

// TestTheRecordingsHoldNoDSN checks that no recording or its text holds the
// userinfo of a URL, as in scheme://user:password@host.
func TestTheRecordingsHoldNoDSN(t *testing.T) {
	t.Parallel()
	userinfo := regexp.MustCompile(`[a-z]+://[^\s/:@"]+:[^\s/@"]+@`)
	files, err := filepath.Glob(filepath.Join(root, "public", "casts", "*"))
	if err != nil {
		t.Fatalf("listing the recordings: %v", err)
	}
	for _, f := range files {
		buf, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("reading %s: %v", f, err)
		}
		if userinfo.Match(buf) {
			t.Errorf("%s holds a URL with a user and a password", f)
		}
	}
}

// readFile returns the text of a file of the repository.
func readFile(t *testing.T, name string) string {
	t.Helper()
	buf, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(buf)
}
