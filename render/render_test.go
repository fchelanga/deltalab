package render

import (
	"github.com/neliusmaina1905/deltalab/matcher"
	"strings"
	"testing"
)

func TestHunks(t *testing.T) {
	a, b := []string{"same\n", "a\n", "end\n"}, []string{"same\n", "b\n", "end\n"}
	opt := Options{Format: "unified", From: "a", To: "b", FromDate: "D", ToDate: "E"}
	if got := Format(a, b, opt); got != "--- a\tD\n+++ b\tE\n@@ -2 +2 @@\n-a\n+b\n" {
		t.Fatal(got)
	}
	opt.Format = "context"
	if got := Format(nil, b, opt); !strings.Contains(got, "*** 0 ****\n--- 1,3 ----\n+ same") {
		t.Fatal(got)
	}
	if got := Format(a, nil, opt); !strings.HasSuffix(got, "--- 0 ----\n") {
		t.Fatal(got)
	}
	if Format(a, a, opt) != "" {
		t.Fatal("spurious hunk")
	}
}
func TestUnicodeDetails(t *testing.T) {
	got := Format([]string{"abc📍ef\n"}, []string{"abc📚ef\n"}, Options{Format: "ndiff"})
	if got != "- abc📍ef\n?    ^\n+ abc📚ef\n?    ^\n" {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "x ", "  x", "foo bar", "aa😀", "\tπ"} {
		a, b := []string{bad, "alpha\n", "extra\n", "z\n"}, []string{"hello", "alPha\n", "z\n"}
		for _, swapped := range []bool{false, true} {
			if swapped {
				a, b = b, a
			}
			var left, right []string
			for _, r := range details(a, b, script(a, b, false)) {
				if r.sign == ' ' || r.sign == '-' {
					left = append(left, r.text)
				}
				if r.sign == ' ' || r.sign == '+' {
					right = append(right, r.text)
				}
			}
			if strings.Join(left, "") != strings.Join(a, "") || strings.Join(right, "") != strings.Join(b, "") {
				t.Fatal("ndiff failed to reconstruct")
			}
		}
	}
}
func TestHTML(t *testing.T) {
	for _, c := range []bool{false, true} {
		opt := Options{Format: "html", From: "<file>", To: "other", Lines: 1, Context: c}
		a, b := []string{"\t<a>&\n", "old\n", "one", "two", "three", "four", "end"}, []string{"\t<a>&\n", "new\n", "one", "two", "three", "four", "END", "more"}
		s := Format(a, b, opt)
		if strings.Contains(s, "<file>") || !strings.Contains(s, "&lt;file&gt;") || !strings.Contains(s, "&lt;a&gt;&amp;") {
			t.Fatal("escaping")
		}
		if strings.Count(s, "<tbody>") != strings.Count(s, "</tbody>") {
			t.Fatal("unbalanced sections")
		}
		if !strings.Contains(Format(nil, nil, opt), "&nbsp;") {
			t.Fatal("empty")
		}
	}
}
func FuzzHTML(f *testing.F) {
	f.Add("x\ny\n", "two\nthree")
	f.Add("same\nalpha\n\tfoobar", "same\nalPha\n\tfoobaR")
	f.Fuzz(func(t *testing.T, a, b string) {
		if len(a)+len(b) > 300 {
			return
		}
		x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
		s := Format(x, y, Options{Format: "html", Context: true, Lines: 2})
		if !strings.Contains(s, "</html>") {
			t.Fatal("missing document")
		}
	})
}

func TestExactVersusCompatible(t *testing.T) {
	a, b := make([]string, 200), make([]string, 200)
	a[0] = "old"
	b[0] = "new"
	if matcher.Cost(script(a, b, true)) != 2 || matcher.Cost(script(a, b, false)) != 400 {
		t.Fatal("boundary")
	}
}
