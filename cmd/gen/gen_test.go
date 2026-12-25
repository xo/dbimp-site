package main

import (
	"slices"
	"testing"
	"time"
)

func TestCells(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want []string
	}{
		{"| a | b |", []string{"a", "b"}},
		{"| `a|b` | c |", []string{"`a|b`", "c"}},
		{`| a \| b | c |`, []string{"a | b", "c"}},
	}
	for _, test := range tests {
		if got := cells(test.in); !slices.Equal(got, test.want) {
			t.Errorf("cells(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestTableAfter(t *testing.T) {
	t.Parallel()
	text := "intro\n\n| Name | Go |\n| --- | --- |\n| a | int64 |\n| b | string |\n\nafter\n"
	rows, err := tableAfter(text, "| Name | Go |")
	if err != nil {
		t.Fatalf("tableAfter: %v", err)
	}
	if len(rows) != 2 || rows[1][1] != "string" {
		t.Errorf("tableAfter = %q, want two rows ending in string", rows)
	}
	if _, err := tableAfter(text, "| Missing |"); err == nil {
		t.Error("tableAfter of a missing header: got no error")
	}
}

func TestOptionDoc(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"Sets the level (D141).\nIt has more text.", "Sets the level. It has more text."},
		{"It stops the query (measured by hand on 3.12.12). Zero sets none.", "It stops the query. Zero sets none."},
		{"It fails (recorded: \"a page of minus one\").", "It fails."},
		{"It is refused (measured and D142), as (D109 and D220 item 3) says.", "It is refused, as says."},
		{"It has none (not measured, source: X), and says so (docs/X.md, \"Y\").", "It has none, and says so."},
		{"A server (the first one) stays.", "A server (the first one) stays."},
	}
	for _, test := range tests {
		if got := optionDoc(test.in); got != test.want {
			t.Errorf("optionDoc(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestParseDriverTable(t *testing.T) {
	t.Parallel()
	row := "| [`x`](https://example.com/x) | X and Y | [`v0.1.0`](https://example.com/v0.1.0) |"
	want := listedDriver{Name: "x", Database: "X and Y", First: "v0.1.0"}
	got, err := parseDriverTable(row + "\n")
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("parseDriverTable with no port = %+v, %v, want %+v", got, err, want)
	}
	want.DefaultPort = "443, or 80 with `tls=false`"
	got, err = parseDriverTable(row + " " + want.DefaultPort + " |\n")
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("parseDriverTable with a port = %+v, %v, want %+v", got, err, want)
	}
}

func TestOldestTested(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"# X\n\nOldest release tested: X 1.2. The hosted service names no release.\n\nText.\n": "X 1.2. The hosted service names no release.",
		"# X\n\nText that says Oldest release tested: X 1.2.\n":                                "",
	} {
		if got := oldestTested(in); got != want {
			t.Errorf("oldestTested(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTransactions(t *testing.T) {
	t.Parallel()
	if transactions(nil) != nil {
		t.Error("transactions of no rows is not nil")
	}
	no := transactions([]Interface{{Name: "driver.ConnBeginTx", Reason: "ErrNotSupported: no transactions"}})
	if no == nil || *no {
		t.Errorf("transactions of a refused BeginTx = %v, want false", no)
	}
}

func TestReadmeFeatures(t *testing.T) {
	t.Parallel()
	want := []string{"One thing that goes on.", "Two with a link."}
	for _, level := range []string{"#", "##"} {
		text := "# x\n\n" + level + " Features\n\n- One thing\n  that goes on.\n- Two with [a link](https://example.com).\n\n" + level + " Next\n\n- Not a feature.\n"
		if got := readmeFeatures(text); !slices.Equal(got, want) {
			t.Errorf("readmeFeatures with the heading level %q = %q, want %q", level, got, want)
		}
	}
}

func TestConvertReleasesNamesNoMaintainer(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	got := convertReleases([]apiRelease{{TagName: "v1", Body: "The questions that Ken answered. Kent stays.", PublishedAt: &at}})
	if want := "The questions that a maintainer answered. Kent stays."; len(got) != 1 || got[0].Body != want {
		t.Errorf("got %+v, want the body %q", got, want)
	}
}
