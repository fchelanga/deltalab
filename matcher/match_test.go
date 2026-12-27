package matcher

import (
	"bytes"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

func dense(a, b []byte) int {
	table := make([][]int, len(a)+1)
	for i := range table {
		table[i] = make([]int, len(b)+1)
	}
	for i, x := range a {
		for j, y := range b {
			if x == y {
				table[i+1][j+1] = table[i][j] + 1
			} else {
				table[i+1][j+1] = max(table[i][j+1], table[i+1][j])
			}
		}
	}
	return len(a) + len(b) - 2*table[len(a)][len(b)]
}

func verify(t *testing.T, a, b []byte, s []Span) int {
	t.Helper()
	ops := Script(len(a), len(b), s)
	i, k := 0, 0
	var replay []byte
	for _, o := range ops {
		if o.I != i || o.K != k || o.J < i || o.L < k || o.J > len(a) || o.L > len(b) || o.J == i && o.L == k {
			t.Fatal("gap or overlap", ops)
		}
		if o.Kind == "equal" {
			if !bytes.Equal(a[i:o.J], b[k:o.L]) {
				t.Fatal("mismatched span", o)
			}
			replay = append(replay, a[i:o.J]...)
		} else {
			replay = append(replay, b[k:o.L]...)
		}
		i, k = o.J, o.L
	}
	if i != len(a) || k != len(b) || !bytes.Equal(replay, b) {
		t.Fatal("incomplete reconstruction")
	}
	return Cost(ops)
}

func differential(t *testing.T, a, b []byte) {
	want := dense(a, b)
	if got := verify(t, a, b, Exact(a, b)); got != want {
		t.Fatalf("LCS got %d want %d", got, want)
	}
	d, ok := FrontierDistance(a, b, want)
	if !ok || d != want {
		t.Fatal("frontier missed optimum")
	}
	if _, ok := FrontierDistance(a, b, want-1); ok {
		t.Fatal("accepted insufficient budget")
	}
	for _, auto := range []bool{true, false} {
		s, _ := Blocks(a, b, nil, auto)
		if verify(t, a, b, s) < want {
			t.Fatal("impossible alignment")
		}
	}
}

func TestRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(213))
	for i := 0; i < 1500; i++ {
		a, b := make([]byte, rng.Intn(46)), make([]byte, rng.Intn(46))
		for j := range a {
			a[j] = byte(rng.Intn(5))
		}
		for j := range b {
			b[j] = byte(rng.Intn(5))
		}
		differential(t, a, b)
	}
}

func TestPopularityBoundary(t *testing.T) {
	for _, n := range []int{199, 200, 201, 300} {
		a := bytes.Repeat([]byte("x"), n)
		b := bytes.Clone(a)
		b[0] = 'y'
		s, stats := Blocks(a, b, nil, true)
		want := 2
		if n >= 200 {
			want = 2 * n
			if stats.Popular != 1 {
				t.Fatal(stats)
			}
		}
		if cost := verify(t, a, b, s); cost != want {
			t.Fatalf("n=%d got %d want %d", n, cost, want)
		}
		if verify(t, a, b, Exact(a, b)) != 2 {
			t.Fatal("exact solver lost tail")
		}
	}
}

func TestTieBreakAndJunk(t *testing.T) {
	s, _ := Blocks([]byte("abcd"), []byte("cdab"), nil, true)
	if !slices.Equal(s, []Span{{0, 2, 2}}) {
		t.Fatal(s)
	}
	s, _ = Blocks([]byte("! a "), []byte("? a "), func(x byte) bool { return x == ' ' }, true)
	if !slices.Equal(s, []Span{{1, 1, 3}}) {
		t.Fatal(s)
	}
	s, _ = Blocks([]byte("a"), []byte("aaa"), nil, false)
	if s[0].B != 0 {
		t.Fatal(s)
	}
}

func TestGroups(t *testing.T) {
	if Groups(nil, 0) != nil {
		t.Fatal("empty")
	}
	ops := Script(11, 11, []Span{{1, 1, 9}})
	for n, want := range map[int]int{0: 2, 4: 2, 5: 1, 20: 1} {
		if g := Groups(ops, n); len(g) != want {
			t.Fatal(n, g)
		}
	}
}
func FuzzAlignment(f *testing.F) {
	f.Add([]byte("01011010"), []byte("01110010"))
	f.Add([]byte{}, []byte{255})
	f.Fuzz(func(t *testing.T, a, b []byte) {
		if len(a)+len(b) <= 120 {
			differential(t, a, b)
		}
	})
}
func BenchmarkEngines(b *testing.B) {
	for _, n := range []int{199, 200, 500} {
		a := bytes.Repeat([]byte("x"), n)
		c := bytes.Clone(a)
		c[0] = 'y'
		for _, method := range []string{"auto", "plain", "exact", "frontier"} {
			b.Run(fmt.Sprintf("%s-%d", method, n), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					switch method {
					case "auto", "plain":
						Blocks(a, c, nil, method == "auto")
					case "exact":
						Exact(a, c)
					case "frontier":
						FrontierDistance(a, c, 2)
					}
				}
			})
		}
	}
}
