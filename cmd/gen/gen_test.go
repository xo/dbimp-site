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

func TestFirstSentence(t *testing.T) {
	t.Parallel()
	if got, want := firstSentence("Sets the level. It has more text."), "Sets the level."; got != want {
		t.Errorf("firstSentence = %q, want %q", got, want)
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
