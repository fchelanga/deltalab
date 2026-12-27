package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNoClobber(t *testing.T) {
	dir := t.TempDir()
	a, b, p, o := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "p"), filepath.Join(dir, "o")
	if err := os.WriteFile(a, []byte("left"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("right"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"make", a, b, p}); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"apply", a, p, b}, {"reverse", a, p, o}, {"apply", b, p, o}, {"make", b, a, p}} {
		if run(args) == nil {
			t.Fatal("unexpected success", args)
		}
	}
	if _, err := os.Stat(o); !os.IsNotExist(err) {
		t.Fatal("partial output")
	}
	if err := run([]string{"reverse", b, p, o}); err != nil {
		t.Fatal(err)
	}
	v, err := os.ReadFile(o)
	if err != nil || string(v) != "left" {
		t.Fatal("incorrect reverse")
	}
}
