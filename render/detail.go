package render

import (
	"github.com/neliusmaina1905/deltalab/matcher"
	"strings"
	"unicode"
)

type record struct {
	sign byte
	text string
}

func space(r rune) bool { return unicode.IsSpace(r) || (r >= 28 && r <= 31) }
func blank(r rune) bool { return r == ' ' || r == '\t' }

// inside returns the best eligible character-level synchronization.
// The cheap length and multiset bounds cannot exclude a better ratio.
func inside(a, b []string) (int, int, []matcher.Span) {
	best := 0.74
	x, y, eqX, eqY := -1, -1, -1, -1
	var selected []matcher.Span
	for j, right := range b {
		v := []rune(right)
		count := map[rune]int{}
		for _, r := range v {
			count[r]++
		}
		for i, left := range a {
			if left == right {
				if eqX < 0 {
					eqX, eqY = i, j
				}
				continue
			}
			u := []rune(left)
			total := float64(len(u) + len(v))
			if 2*float64(min(len(u), len(v)))/total <= best {
				continue
			}
			hits := 0
			used := map[rune]int{}
			for _, r := range u {
				used[r]++
				if used[r] <= count[r] {
					hits++
				}
			}
			if 2*float64(hits)/total <= best {
				continue
			}
			spans, _ := matcher.Blocks(u, v, blank, true)
			matched := 0
			for _, s := range spans {
				matched += s.N
			}
			ratio := 2 * float64(matched) / total
			if ratio > best {
				best, x, y, selected = ratio, i, j, spans
			}
		}
	}
	if best < .75 {
		return eqX, eqY, nil
	}
	return x, y, selected
}

func markers(s string, tags []rune) string {
	for i, r := range []rune(s) {
		if tags[i] == ' ' && space(r) {
			tags[i] = r
		}
	}
	return strings.TrimRightFunc(string(tags), space)
}

func details(a, b []string, ops []matcher.Op) []record {
	var rows []record
	emit := func(sign byte, lines []string) {
		for _, s := range lines {
			rows = append(rows, record{sign, s})
		}
	}
	var change func([]string, []string)
	change = func(old, newLines []string) {
		i, j, spans := inside(old, newLines)
		if i < 0 {
			if len(newLines) < len(old) {
				emit('+', newLines)
				emit('-', old)
			} else {
				emit('-', old)
				emit('+', newLines)
			}
			return
		}
		change(old[:i], newLines[:j])
		line, next := old[i], newLines[j]
		if line == next {
			rows = append(rows, record{' ', line})
		} else {
			left, right := []rune(line), []rune(next)
			lt, rt := make([]rune, len(left)), make([]rune, len(right))
			for _, op := range matcher.Script(len(left), len(right), spans) {
				sign := map[string]rune{"equal": ' ', "replace": '^', "insert": '+', "delete": '-'}[op.Kind]
				for p := op.I; p < op.J; p++ {
					lt[p] = sign
				}
				for p := op.K; p < op.L; p++ {
					rt[p] = sign
				}
			}
			rows = append(rows, record{'-', line})
			if tag := markers(line, lt); tag != "" {
				rows = append(rows, record{'?', tag + "\n"})
			}
			rows = append(rows, record{'+', next})
			if tag := markers(next, rt); tag != "" {
				rows = append(rows, record{'?', tag + "\n"})
			}
		}
		change(old[i+1:], newLines[j+1:])
	}
	for _, op := range ops {
		switch op.Kind {
		case "replace":
			change(a[op.I:op.J], b[op.K:op.L])
		case "insert":
			emit('+', b[op.K:op.L])
		case "delete":
			emit('-', a[op.I:op.J])
		case "equal":
			emit(' ', a[op.I:op.J])
		}
	}
	return rows
}
