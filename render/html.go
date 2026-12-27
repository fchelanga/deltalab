package render

import (
	_ "embed"
	"fmt"
	"html"
	"strings"
)

// The static XHTML shell comes from CPython's HtmlDiff. See reference/LICENSE.
//
//go:embed shell.txt
var shell string

func tabs(lines []string) []string {
	out := make([]string, len(lines))
	for i, s := range lines {
		var b strings.Builder
		col := 0
		for _, r := range strings.TrimSuffix(s, "\n") {
			if r == '\t' {
				n := 8 - col%8
				b.WriteString(strings.Repeat("\t", n))
				col += n
			} else {
				if r == 0 {
					r = ' '
				}
				b.WriteRune(r)
				col++
			}
		}
		out[i] = b.String()
	}
	return out
}

type pair struct {
	a, b         string
	changed, gap bool
}

var markup = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", " ", "&nbsp;")
var spans = strings.NewReplacer("\x00+", `<span class="diff_add">`, "\x00-", `<span class="diff_sub">`, "\x00^", `<span class="diff_chg">`, "\x01", "</span>", "\t", "&nbsp;")

func decorate(text, marks string) string {
	var b strings.Builder
	tags := []rune(marks)
	var last rune
	for i, r := range []rune(text) {
		var next rune
		if i < len(tags) && strings.ContainsRune("+-^", tags[i]) {
			next = tags[i]
		}
		if next != last {
			if last != 0 {
				b.WriteByte(1)
			}
			if next != 0 {
				b.WriteByte(0)
				b.WriteRune(next)
			}
		}
		b.WriteRune(r)
		last = next
	}
	if last != 0 {
		b.WriteByte(1)
	}
	return b.String()
}
func cell(side, num int, text string) string {
	id, label := "", ""
	if num > 0 {
		label = fmt.Sprint(num)
		id = fmt.Sprintf(` id="%s0_%s"`, []string{"from", "to"}[side], label)
	}
	return fmt.Sprintf(`<td class="diff_header"%s>%s</td><td nowrap="nowrap">%s</td>`, id, label, spans.Replace(strings.TrimRightFunc(markup.Replace(text), space)))
}

// align uses signed padding debt to place unequal replacement runs on
// opposite sides of a synchronization point. A marker consumes two records.
func align(rs []record) []pair {
	var columns [2][]string
	var flags [2][]bool
	var numbers [2]int
	push := func(side int, text string, changed, pad bool) {
		n := 0
		if !pad {
			numbers[side]++
			n = numbers[side]
		}
		columns[side] = append(columns[side], cell(side, n, text))
		flags[side] = append(flags[side], changed)
	}
	debt := 0
	flush := func() {
		for debt < 0 {
			push(1, "", true, true)
			debt++
		}
		for debt > 0 {
			push(0, "", true, true)
			debt--
		}
	}
	for len(rs) > 0 {
		var look strings.Builder
		for _, r := range rs[:min(4, len(rs))] {
			look.WriteByte(r.sign)
		}
		s := look.String()
		if s[0] == ' ' {
			push(0, rs[0].text, false, false)
			push(1, rs[0].text, false, false)
			rs = rs[1:]
			continue
		}
		if strings.HasPrefix(s, "-?+") || strings.HasPrefix(s, "-+?") {
			for side := 0; side < 2; side++ {
				t := rs[0].text
				rs = rs[1:]
				if len(rs) > 0 && rs[0].sign == '?' {
					t = decorate(t, rs[0].text)
					rs = rs[1:]
				}
				push(side, t, true, false)
			}
			continue
		}
		side := 0
		if s[0] == '+' {
			side = 1
			debt++
		} else {
			debt--
		}
		t := rs[0].text
		if t == "" {
			t = " "
		}
		if !(strings.HasPrefix(s, "--++") || strings.HasPrefix(s, "+--")) &&
			(strings.HasPrefix(s, "--?+") || strings.HasPrefix(s, "--+") || strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "+ ") || strings.HasPrefix(s, "+-")) {
			flush()
		}
		push(side, "\x00"+s[:1]+t+"\x01", true, false)
		rs = rs[1:]
	}
	flush()
	out := make([]pair, len(columns[0]))
	for i := range out {
		out[i] = pair{columns[0][i], columns[1][i], flags[0][i] || flags[1][i], false}
	}
	return out
}

func cropped(rows []pair, n int) []pair {
	var out []pair
	cursor := 0
	for i, p := range rows {
		if !p.changed || i < cursor {
			continue
		}
		start := max(i-n, cursor)
		if start > cursor {
			out = append(out, pair{gap: true})
		}
		end := min(len(rows), i+n+1)
		for j := i + 1; j < end; j++ {
			if rows[j].changed {
				end = min(len(rows), j+n+1)
			}
		}
		out = append(out, rows[start:end]...)
		cursor = end
	}
	return out
}

func htmlDiff(a, b []string, o Options) string {
	a, b = tabs(a), tabs(b)
	rows := align(details(a, b, script(a, b, o.Exact)))
	n := min(max(0, o.Lines), len(rows))
	if o.Context {
		rows = cropped(rows, n)
	}
	if len(rows) == 0 {
		label := "Empty File"
		if o.Context {
			label = "No Differences Found"
		}
		s := "<td></td><td>&nbsp;" + label + "&nbsp;</td>"
		rows = []pair{{s, s, false, false}}
	}
	href, id := make([]string, len(rows)), make([]string, len(rows))
	last, num := 0, 0
	for i, p := range rows {
		if p.changed && (i == 0 || !rows[i-1].changed) {
			id[max(0, i-n)] = fmt.Sprintf(` id="difflib_chg_to0__%d"`, num)
			num++
			last = i
			href[i] = fmt.Sprintf(`<a href="#difflib_chg_to0__%d">n</a>`, num)
		}
	}
	if !rows[0].changed {
		href[0] = `<a href="#difflib_chg_to0__0">f</a>`
	}
	href[last] = `<a href="#difflib_chg_to0__top">t</a>`
	var lines strings.Builder
	for i, p := range rows {
		if p.gap {
			if i > 0 {
				lines.WriteString("        </tbody>        \n        <tbody>\n")
			}
			continue
		}
		fmt.Fprintf(&lines, `            <tr><td class="diff_next"%s>%s</td>%s<td class="diff_next">%s</td>%s</tr>`+"\n", id[i], href[i], p.a, href[i], p.b)
	}
	return strings.NewReplacer("FROM_NAME", html.EscapeString(o.From), "TO_NAME", html.EscapeString(o.To), "@@ROWS@@", lines.String()).Replace(shell)
}
