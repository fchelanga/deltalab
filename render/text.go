// Package render formats half-open edit operations using CPython's conventions.
package render

import (
	"fmt"
	"github.com/neliusmaina1905/deltalab/matcher"
	"strconv"
	"strings"
)

type Options struct {
	Format                     string
	From, To, FromDate, ToDate string
	Lines                      int
	Context, Exact             bool
}

func script(a, b []string, exact bool) []matcher.Op {
	var s []matcher.Span
	if exact {
		s = matcher.Exact(a, b)
	} else {
		s, _ = matcher.Blocks(a, b, nil, true)
	}
	return matcher.Script(len(a), len(b), s)
}

func Format(a, b []string, o Options) string {
	if o.Format == "html" {
		return htmlDiff(a, b, o)
	}
	ops := script(a, b, o.Exact)
	var out strings.Builder
	if o.Format == "ndiff" {
		for _, r := range details(a, b, ops) {
			out.WriteByte(r.sign)
			out.WriteByte(' ')
			out.WriteString(r.text)
		}
		return out.String()
	}
	unified := o.Format == "unified"
	for idx, g := range matcher.Groups(ops, o.Lines) {
		if idx == 0 {
			if unified {
				fmt.Fprintf(&out, "--- %s\t%s\n+++ %s\t%s\n", o.From, o.FromDate, o.To, o.ToDate)
			} else {
				fmt.Fprintf(&out, "*** %s\t%s\n--- %s\t%s\n", o.From, o.FromDate, o.To, o.ToDate)
			}
		}
		x, y := g[0], g[len(g)-1]
		old, newRange := interval(x.I, y.J, unified), interval(x.K, y.L, unified)
		if unified {
			fmt.Fprintf(&out, "@@ -%s +%s @@\n", old, newRange)
			for _, e := range g {
				if e.Kind == "equal" {
					write(&out, " ", a[e.I:e.J])
					continue
				}
				write(&out, "-", a[e.I:e.J])
				write(&out, "+", b[e.K:e.L])
			}
		} else {
			fmt.Fprintf(&out, "***************\n*** %s ****\n", old)
			for side := 0; side < 2; side++ {
				if side == 1 {
					fmt.Fprintf(&out, "--- %s ----\n", newRange)
				}
				show := false
				for _, e := range g {
					if e.Kind != "equal" && (side == 0 && e.J > e.I || side == 1 && e.L > e.K) {
						show = true
					}
				}
				if !show {
					continue
				}
				for _, e := range g {
					prefix := map[string]string{"equal": "  ", "delete": "- ", "insert": "+ ", "replace": "! "}[e.Kind]
					if side == 0 {
						write(&out, prefix, a[e.I:e.J])
					} else {
						write(&out, prefix, b[e.K:e.L])
					}
				}
			}
		}
	}
	return out.String()
}
func write(b *strings.Builder, prefix string, lines []string) {
	for _, s := range lines {
		b.WriteString(prefix)
		b.WriteString(s)
	}
}
func interval(i, j int, unified bool) string {
	if i == j {
		if unified {
			return strconv.Itoa(i) + ",0"
		}
		return strconv.Itoa(i)
	}
	if j-i == 1 {
		return strconv.Itoa(j)
	}
	if unified {
		return fmt.Sprintf("%d,%d", i+1, j-i)
	}
	return fmt.Sprintf("%d,%d", i+1, j)
}
