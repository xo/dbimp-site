package main

import (
	"context"
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		language string
		src      string
		want     []string
	}{
		{"sql", "select '<b>' from t;", []string{
			`<span style="color:#c678dd">select</span> <span style="color:#98c379">&#39;&lt;b&gt;&#39;</span> <span style="color:#61afef">from</span> t;`,
		}},
		{"sh", "go run ./first # x", []string{
			`<span style="color:#61afef">go</span> run ./first <span style="color:#5c6370;font-style:italic"># x</span>`,
		}},
		{"json", `{"a": [1, null]}`, []string{
			`{<span style="color:#98c379">&#34;a&#34;</span>: [<span style="color:#d19a66">1</span>, <span style="color:#d19a66">null</span>]}`,
		}},
	} {
		got, err := h.lines(context.Background(), test.language, []byte(test.src))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s %q: got\n%q\nwant\n%q", test.language, test.src, got, test.want)
		}
	}
}

func TestLinesOfGo(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.lines(context.Background(), "go", []byte("x := 1 // <n>\ny := \"a\""))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(got), got)
	}
	// The comment is colored, and its text is escaped.
	if !slices.ContainsFunc(got, func(l string) bool { return len(l) > 0 && l != "x := 1 // &lt;n&gt;" }) {
		t.Errorf("the lines have no color: %q", got)
	}
}

func TestLinesOfAnotherLanguage(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.lines(context.Background(), "yaml", []byte("a: 1")); err == nil {
		t.Error("lines colored yaml, which has no grammar")
	}
}

func TestKey(t *testing.T) {
	// src/lib/highlight.test.mjs checks the same key.
	if got, want := Key("sql", "select 1;"), "sql:354b7196c9ba5fb4b21cf615bb6ec4cd5c07503c34229feef033fc081a8c03f4"; got != want {
		t.Errorf("Key = %s, want %s", got, want)
	}
}
