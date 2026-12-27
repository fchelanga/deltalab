package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkloads(t *testing.T) {
	for _, family := range []string{"prefix", "periodic", "rotation", "sparse", "wide"} {
		a, b := workload(task{0, family, 199, 5})
		x, y := workload(task{0, family, 200, 5})
		if string(x[:199]) != string(a) || string(y[:199]) != string(b) {
			t.Fatal("unpaired")
		}
		evaluate(x, y)
	}
}
func TestEnumeration(t *testing.T) {
	folder := t.TempDir()
	exhaustive(folder, 3)
	if _, err := os.Stat(filepath.Join(folder, "exhaustive.csv")); err != nil {
		t.Fatal(err)
	}
}
