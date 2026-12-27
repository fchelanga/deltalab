package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNewlines(t *testing.T) {
	if len(Lines("")) != 0 || !slices.Equal(Lines("a\rb\r\nc\n\nd"), []string{"a\n", "b\n", "c\n", "\n", "d"}) {
		t.Fatal("bad records")
	}
}
func TestFlags(t *testing.T) {
	for _, args := range [][]string{nil, {"-l", "-1", "a", "b"}, {"--bad", "a", "b"}, {"a"}, {"a", "b", "c"}, {"-l"}, {"-l", "oops", "a", "b"}} {
		var out, err bytes.Buffer
		if Run(args, &out, &err) != 2 || out.Len() != 0 || !strings.Contains(err.String(), "error:") {
			t.Fatal(args)
		}
	}
	o, _, e := Parse([]string{"-cmnu", "-l0", "--", "-a", "-b"})
	if e != nil || o.Format != "unified" || o.Lines != 0 || o.From != "-a" {
		t.Fatal(o, e)
	}
}
func TestFiles(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "a"), filepath.Join(d, "b")
	var out, err bytes.Buffer
	if Run([]string{"-h"}, &out, &err) != 0 {
		t.Fatal("help")
	}
	if Run([]string{a, b}, &out, &err) != 1 {
		t.Fatal("missing")
	}
	for p, s := range map[string]string{a: "old\n", b: "new\n"} {
		if os.WriteFile(p, []byte(s), 0600) != nil {
			t.Fatal(p)
		}
	}
	for _, arg := range []string{"-u", "-c", "-n", "-m"} {
		out.Reset()
		if Run([]string{arg, a, b}, &out, &err) != 0 || !strings.Contains(out.String(), "old") {
			t.Fatal(arg)
		}
	}
}
