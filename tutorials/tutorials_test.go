package tutorials_test

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// getenvPattern finds the environment variables that a program reads.
var getenvPattern = regexp.MustCompile(`os\.Getenv\("([A-Z0-9_]+)"\)`)

// commandPrefix starts each command line in the expected output of a program that
// takes arguments.
const commandPrefix = "$ go run "

// TestPrograms runs each program that has an expected.txt, and compares its
// output with the file. A program that reads an environment variable that is
// not set is skipped, because it needs a server.
func TestPrograms(t *testing.T) {
	var dirs []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if _, err := os.Stat(filepath.Join(path, "main.go")); err == nil {
			dirs = append(dirs, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the directories: %v", err)
	}
	for _, dir := range dirs {
		t.Run(filepath.ToSlash(dir), func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join(dir, "expected.txt"))
			if err != nil {
				t.Skip("no expected.txt")
			}
			if strings.HasPrefix(string(want), commandPrefix) {
				testCommands(t, string(want))
				return
			}
			src, err := os.ReadFile(filepath.Join(dir, "main.go"))
			if err != nil {
				t.Fatalf("reading main.go: %v", err)
			}
			for _, m := range getenvPattern.FindAllStringSubmatch(string(src), -1) {
				if os.Getenv(m[1]) == "" {
					t.Skipf("%s is not set", m[1])
				}
			}
			got := run(t, "./"+filepath.ToSlash(dir))
			if got != string(want) {
				t.Errorf("output of %s differs\ngot:\n%s\nwant:\n%s", dir, got, want)
			}
		})
	}
}

// testCommands runs a program that takes arguments. The expected file holds
// each command line, which starts with "$ go run ", and then its output.
func testCommands(t *testing.T, expected string) {
	t.Helper()
	var blocks []string
	for line := range strings.Lines(expected) {
		if strings.HasPrefix(line, commandPrefix) {
			blocks = append(blocks, "")
		}
		blocks[len(blocks)-1] += line
	}
	for _, block := range blocks {
		cmdLine, want, _ := strings.Cut(block, "\n")
		fields := strings.Fields(strings.TrimPrefix(cmdLine, commandPrefix))
		skip := false
		for i, f := range fields {
			value := os.ExpandEnv(strings.Trim(f, `"`))
			if value == "" {
				t.Logf("skipping %q: an environment variable is not set", cmdLine)
				skip = true
			}
			fields[i] = value
		}
		if skip {
			continue
		}
		got := run(t, fields...)
		if got != want {
			t.Errorf("output of %s differs\ngot:\n%s\nwant:\n%s", cmdLine, got, want)
		}
	}
}

// run runs go run with args and returns its standard output.
func run(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"run"}, args...)...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("running go run %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String()
}
