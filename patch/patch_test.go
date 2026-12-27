package patch

import (
	"bytes"
	"encoding/json"
	"testing"
)

func roundTrip(t *testing.T, a, b []byte) {
	d, err := Build(a, b)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := doc.Apply(a, false)
	if err != nil || !bytes.Equal(got, b) {
		t.Fatal("forward", err)
	}
	got, err = doc.Apply(b, true)
	if err != nil || !bytes.Equal(got, a) {
		t.Fatal("inverse", err)
	}
}
func TestRoundTrip(t *testing.T) {
	for _, s := range []string{"", "\x00\xff\n\r\n", "a\nb\nc", "β\n\t", "\n\n"} {
		for _, q := range []string{s, "", "\xff\x00\n", "a\nc\n"} {
			roundTrip(t, []byte(s), []byte(q))
		}
	}
}
func TestRejection(t *testing.T) {
	for _, edit := range []func(*Document){
		func(d *Document) { d.Version = 2 },
		func(d *Document) { d.Before = "other" },
		func(d *Document) { d.After = "other" },
		func(d *Document) { d.Changes[0].Keep = -1 },
		func(d *Document) { d.Changes[0].Keep = int(^uint(0) >> 1) },
		func(d *Document) { d.Changes[0].Old = []byte("wrong") },
		func(d *Document) { d.Changes[0].New = []byte("wrong") },
	} {
		a := []byte("hello\na")
		d, _ := Build(a, []byte("hello\nb"))
		edit(&d)
		if out, err := d.Apply(a, false); err == nil || out != nil {
			t.Fatal("partial or accepted result")
		}
	}
	for _, s := range []string{"{}{}", "{", "{\"extra\":2}"} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Fatal(s)
		}
	}
	a := bytes.Repeat([]byte("x\n"), 5001)
	if _, err := Build(a, a); err == nil {
		t.Fatal("work budget bypassed")
	}
}
func FuzzInverse(f *testing.F) {
	f.Add([]byte{0, 255, 10}, []byte("x\n"))
	f.Fuzz(func(t *testing.T, a, b []byte) {
		if len(a)+len(b) < 500 {
			roundTrip(t, a, b)
		}
	})
}
