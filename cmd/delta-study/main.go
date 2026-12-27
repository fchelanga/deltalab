// Command delta-study measures edit inflation, directional asymmetry and
// threshold sensitivity. Output is ordered independently of worker scheduling.
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"github.com/neliusmaina1905/deltalab/matcher"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
)

type task struct {
	index      int
	family     string
	size, seed int
}
type measure struct{ auto, plain, exact, reverse, probes, popular int }

func evaluate(a, b []byte) measure {
	score := func(x, y []byte, s []matcher.Span) int { return matcher.Cost(matcher.Script(len(x), len(y), s)) }
	forward, stats := matcher.Blocks(a, b, nil, true)
	plain, _ := matcher.Blocks(a, b, nil, false)
	backward, _ := matcher.Blocks(b, a, nil, true)
	exact := score(a, b, matcher.Exact(a, b))
	d, ok := matcher.FrontierDistance(a, b, exact)
	if !ok || d != exact {
		panic("exact solvers disagree")
	}
	m := measure{score(a, b, forward), score(a, b, plain), exact, score(b, a, backward), stats.Probes, stats.Popular}
	if m.auto < exact || m.plain < exact || m.reverse < exact {
		panic("invalid edit cost")
	}
	return m
}

func workload(t task) ([]byte, []byte) {
	// Common random numbers across sizes. The 199-token cases share a prefix
	// with the 200-token cases for each paired seed and family.
	rng := rand.New(rand.NewSource(int64(90177 + t.seed)))
	a, b := make([]byte, t.size), make([]byte, t.size)
	alphabet := 4
	if t.family == "wide" {
		alphabet = 64
	}
	for i := range a {
		a[i] = byte(rng.Intn(alphabet))
		b[i] = a[i]
		switch t.family {
		case "prefix":
			if i == 0 {
				b[i] = 99
			}
		case "rotation":
			if i == 0 {
				b[i] = 99
			} else {
				b[i] = a[i-1]
			}
		case "periodic":
			a[i] = byte(i % 3)
			b[i] = byte((i + 1) % 3)
		case "sparse", "wide":
			if rng.Intn(10) == 0 {
				b[i] = byte((int(a[i]) + 1) % alphabet)
			}
		default:
			panic("unknown family")
		}
	}
	return a, b
}
func check(err error) {
	if err != nil {
		panic(err)
	}
}
func write(path string, records [][]string) {
	f, err := os.Create(path)
	check(err)
	w := csv.NewWriter(f)
	check(w.WriteAll(records))
	check(f.Close())
}
func ints(values ...int) []string {
	var out []string
	for _, v := range values {
		out = append(out, strconv.Itoa(v))
	}
	return out
}

func sweep(dir string, workers int) {
	var tasks []task
	for _, family := range []string{"prefix", "rotation", "sparse", "wide", "periodic"} {
		for _, size := range []int{64, 128, 192, 198, 199, 200, 201, 202, 256, 384} {
			seeds := 32
			if family == "periodic" {
				seeds = 1
			}
			for seed := 0; seed < seeds; seed++ {
				tasks = append(tasks, task{len(tasks), family, size, seed})
			}
		}
	}
	rows := make([][]string, len(tasks)+1)
	rows[0] = []string{"family", "size", "seed", "auto", "plain", "exact", "reverse", "probes", "popular"}
	jobs := make(chan task)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				m := evaluate(workload(t))
				rows[t.index+1] = append([]string{t.family}, ints(t.size, t.seed, m.auto, m.plain, m.exact, m.reverse, m.probes, m.popular)...)
			}
		}()
	}
	for _, t := range tasks {
		jobs <- t
	}
	close(jobs)
	wg.Wait()
	write(filepath.Join(dir, "sweep.csv"), rows)
	fmt.Println("Sweep records", len(tasks))
}

func word(i int) []byte { return []byte(strconv.FormatInt(int64(i+1), 2)[1:]) }
func exhaustive(dir string, depth int) {
	n := (1 << (depth + 1)) - 1
	rows := [][]string{{"left_length", "right_length", "pairs", "suboptimal", "asymmetric", "max_excess", "witness_a", "witness_b"}}
	total, suboptimal, asymmetric := 0, 0, 0
	for l := 0; l <= depth; l++ {
		for r := 0; r <= depth; r++ {
			count, worse, diff, worst := 0, 0, 0, 0
			wa, wb := "", ""
			for i := (1 << l) - 1; i < (2<<l)-1; i++ {
				a := word(i)
				for j := (1 << r) - 1; j < (2<<r)-1; j++ {
					b := word(j)
					m := evaluate(a, b)
					count++
					if m.auto > m.exact {
						worse++
					}
					if m.auto != m.reverse {
						diff++
					}
					if gap := m.auto - m.exact; gap > worst {
						worst, wa, wb = gap, string(a), string(b)
					}
				}
			}
			total += count
			suboptimal += worse
			asymmetric += diff
			rows = append(rows, append(ints(l, r, count, worse, diff, worst), wa, wb))
		}
	}
	if total != n*n {
		panic("incomplete enumeration")
	}
	write(filepath.Join(dir, "exhaustive.csv"), rows)
	fmt.Println("Ordered pairs", total, "suboptimal", suboptimal, "asymmetric", asymmetric)
}
func main() {
	depth := flag.Int("depth", 8, "maximum binary word length, from 0 to 10")
	workers := flag.Int("workers", min(8, runtime.GOMAXPROCS(0)), "concurrent sweep workers")
	dir := flag.String("out", "evidence", "results directory")
	flag.Parse()
	if *depth < 0 || *depth > 10 || *workers < 1 || *workers > 64 {
		fmt.Fprintln(os.Stderr, "invalid depth or workers")
		os.Exit(2)
	}
	check(os.MkdirAll(*dir, 0755))
	exhaustive(*dir, *depth)
	sweep(*dir, *workers)
}
