// Package matcher compares sequences of arbitrary comparable tokens.
// All coordinates are half-open and measured in tokens, never in bytes.
package matcher

import "sort"

type Span struct{ A, B, N int }
type Op struct {
	Kind       string
	I, J, K, L int
}
type Stats struct{ Probes, Popular, Regions int }

// Blocks implements the longest contiguous anchor policy of SequenceMatcher.
// Popular tokens may extend a seed but cannot start a sparse match.
func Blocks[T comparable](a, b []T, junk func(T) bool, auto bool) ([]Span, Stats) {
	pos := make(map[T][]int)
	excluded := make(map[T]bool)
	for j, v := range b {
		pos[v] = append(pos[v], j)
	}
	var stats Stats
	for v, js := range pos {
		if junk != nil && junk(v) {
			excluded[v] = true
			delete(pos, v)
		} else if auto && len(b) >= 200 && len(js) > len(b)/100+1 {
			stats.Popular++
			delete(pos, v)
		}
	}
	type region struct{ x, y, u, v int }
	stack := []region{{0, len(a), 0, len(b)}}
	var blocks []Span
	// Epochs replace copying or clearing a DP row for each source token.
	// Iterate candidate positions backwards so j-1 still denotes the prior row.
	length := make([]int, len(b)+1)
	stamp := make([]int, len(b)+1)
	epoch := 0
	for len(stack) > 0 {
		stats.Regions++
		r := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		best := Span{r.x, r.u, 0}
		epoch++ // stale cells from an earlier region must never continue this match
		for i := r.x; i < r.y; i++ {
			epoch++
			js := pos[a[i]]
			for h := sort.SearchInts(js, r.v) - 1; h >= 0 && js[h] >= r.u; h-- {
				j := js[h]
				stats.Probes++
				n := 1
				if stamp[j] == epoch-1 {
					n += length[j]
				}
				stamp[j+1] = epoch
				length[j+1] = n
				if n > best.N || (n == best.N && i-n+1 == best.A && j-n+1 < best.B) {
					best = Span{i - n + 1, j - n + 1, n}
				}
			}
		}
		for _, skip := range []bool{false, true} {
			for best.A > r.x && best.B > r.u && excluded[b[best.B-1]] == skip && a[best.A-1] == b[best.B-1] {
				best.A--
				best.B--
				best.N++
			}
			for best.A+best.N < r.y && best.B+best.N < r.v && excluded[b[best.B+best.N]] == skip && a[best.A+best.N] == b[best.B+best.N] {
				best.N++
			}
		}
		if best.N == 0 {
			continue
		}
		blocks = append(blocks, best)
		if best.A > r.x && best.B > r.u {
			stack = append(stack, region{r.x, best.A, r.u, best.B})
		}
		if best.A+best.N < r.y && best.B+best.N < r.v {
			stack = append(stack, region{best.A + best.N, r.y, best.B + best.N, r.v})
		}
	}
	sort.Slice(blocks, func(i, j int) bool { return blocks[i].A < blocks[j].A })
	return merge(blocks), stats
}

func merge(blocks []Span) []Span {
	out := blocks[:0]
	for _, s := range blocks {
		if len(out) > 0 {
			p := &out[len(out)-1]
			if p.A+p.N == s.A && p.B+p.N == s.B {
				p.N += s.N
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

// Script covers both sequences once. A replacement costs deletion plus insertion.
func Script(a, b int, blocks []Span) []Op {
	var ops []Op
	x, y := 0, 0
	for idx := 0; idx <= len(blocks); idx++ {
		s := Span{a, b, 0}
		if idx < len(blocks) {
			s = blocks[idx]
		}
		if x < s.A || y < s.B {
			k := "replace"
			if s.A == x {
				k = "insert"
			} else if s.B == y {
				k = "delete"
			}
			ops = append(ops, Op{k, x, s.A, y, s.B})
		}
		if s.N > 0 {
			ops = append(ops, Op{"equal", s.A, s.A + s.N, s.B, s.B + s.N})
		}
		x, y = s.A+s.N, s.B+s.N
	}
	return ops
}

func Cost(ops []Op) int {
	c := 0
	for _, o := range ops {
		if o.Kind != "equal" {
			c += o.J - o.I + o.L - o.K
		}
	}
	return c
}

// Groups splits at gaps longer than two context windows.
func Groups(ops []Op, n int) [][]Op {
	if len(ops) == 0 {
		return nil
	}
	n = min(max(n, 0), max(ops[len(ops)-1].J, ops[len(ops)-1].L))
	var out [][]Op
	var g []Op
	for i, o := range ops {
		if o.Kind == "equal" {
			if i == 0 {
				o.I = max(o.I, o.J-n)
				o.K = max(o.K, o.L-n)
			}
			if i == len(ops)-1 {
				o.J = min(o.J, o.I+n)
				o.L = min(o.L, o.K+n)
			}
			if o.J-o.I > 2*n {
				g = append(g, Op{"equal", o.I, o.I + n, o.K, o.K + n})
				out = append(out, g)
				g = nil
				o.I = o.J - n
				o.K = o.L - n
			}
		}
		g = append(g, o)
	}
	if len(g) > 1 || g[0].Kind != "equal" {
		out = append(out, g)
	}
	return out
}
