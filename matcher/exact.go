package matcher

// Exact reconstructs a longest common subsequence by splitting the longer
// input and reusing two frontier rows across all recursion levels.
func Exact[T comparable](a, b []T) []Span {
	if len(a) < len(b) {
		s := Exact(b, a)
		for i := range s {
			s[i].A, s[i].B = s[i].B, s[i].A
		}
		return s
	}
	left, right := make([]int, len(b)+1), make([]int, len(b)+1)
	var result []Span
	var walk func(int, int, int, int)
	walk = func(i, j, k, l int) {
		if i == j || k == l {
			return
		}
		if j-i == 1 {
			for t := k; t < l; t++ {
				if b[t] == a[i] {
					result = append(result, Span{i, t, 1})
					break
				}
			}
			return
		}
		mid := (i + j) / 2
		width := l - k
		row(a[i:mid], b[k:l], left[:width+1], false)
		row(a[mid:j], b[k:l], right[:width+1], true)
		best, p := -1, 0
		for t := 0; t <= width; t++ {
			if score := left[t] + right[width-t]; score > best {
				p, best = t, score
			}
		}
		// Neither row is read after this point, so both children can reuse them.
		if best > 0 {
			walk(i, mid, k, k+p)
			walk(mid, j, k+p, l)
		}
	}
	walk(0, len(a), 0, len(b))
	return merge(result)
}

func row[T comparable](a, b []T, d []int, reverse bool) {
	clear(d)
	for i := range a {
		diag := 0
		x := i
		if reverse {
			x = len(a) - 1 - i
		}
		for j := range b {
			y := j
			if reverse {
				y = len(b) - 1 - j
			}
			prev := d[j+1]
			if a[x] == b[y] {
				d[j+1] = diag + 1
			} else {
				d[j+1] = max(prev, d[j])
			}
			diag = prev
		}
	}
}

// FrontierDistance is a second exact method for auditing short edit scripts.
// Myers' frontier stores the furthest reachable x along each diagonal.
// Returns (-1,false) if no path fits the supplied edit budget.
func FrontierDistance[T comparable](a, b []T, budget int) (int, bool) {
	budget = min(budget, len(a)+len(b))
	if budget < 0 || len(a)-len(b) > budget || len(b)-len(a) > budget {
		return -1, false
	}
	v := make([]int, 2*budget+3)
	off := budget + 1
	for d := 0; d <= budget; d++ {
		for k := -d; k <= d; k += 2 {
			p := k + off
			var x int
			if k == -d || (k != d && v[p-1] < v[p+1]) {
				x = v[p+1]
			} else {
				x = v[p-1] + 1
			}
			y := x - k
			for x < len(a) && y < len(b) && a[x] == b[y] {
				x++
				y++
			}
			v[p] = x
			if x >= len(a) && y >= len(b) {
				return d, true
			}
		}
	}
	return -1, false
}
