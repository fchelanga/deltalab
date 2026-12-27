package cli

import (
	_ "embed"
	"errors"
	"fmt"
	"github.com/neliusmaina1905/deltalab/render"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed help.txt
var help string

func Parse(args []string) (render.Options, bool, error) {
	opt := render.Options{Lines: 3, Format: "context"}
	var paths, bad []string
	var u, n, m, stop bool
	for i := 0; i < len(args); i++ {
		s := args[i]
		if s == "--" && !stop {
			stop = true
			continue
		}
		if stop || !strings.HasPrefix(s, "-") || s == "-" {
			paths = append(paths, s)
			continue
		}
		key, val, has := strings.Cut(s, "=")
		if key == "--help" || key == "--h" || key == "--he" || key == "--hel" {
			return opt, true, nil
		}
		if key == "--lines" || key == "--l" || key == "--li" || key == "--lin" || key == "--line" {
			key = "-l"
		}
		if strings.HasPrefix(key, "--") {
			bad = append(bad, s)
			continue
		}
		flags := key[1:]
		for j := 0; j < len(flags); j++ {
			switch flags[j] {
			case 'u':
				u = true
			case 'm':
				m = true
			case 'n':
				n = true
			case 'c':
				opt.Context = true
			case 'h':
				return opt, true, nil
			case 'l':
				if j+1 < len(flags) {
					val = flags[j+1:]
				} else if !has {
					if i+1 == len(args) {
						return opt, false, errors.New("argument -l/--lines: expected one argument")
					}
					i++
					val = args[i]
					if _, err := strconv.Atoi(val); strings.HasPrefix(val, "-") && err != nil {
						return opt, false, errors.New("argument -l/--lines: expected one argument")
					}
				}
				v, err := strconv.Atoi(strings.TrimSpace(val))
				if err != nil {
					return opt, false, fmt.Errorf("argument -l/--lines: invalid int value: '%s'", val)
				}
				if v < 0 {
					return opt, false, errors.New("context size must be nonnegative")
				}
				opt.Lines = v
				j = len(flags)
			default:
				bad = append(bad, s)
				j = len(flags)
			}
		}
	}
	if len(paths) == 0 {
		return opt, false, errors.New("the following arguments are required: fromfile, tofile")
	}
	if len(paths) == 1 {
		return opt, false, errors.New("the following arguments are required: tofile")
	}
	bad = append(bad, paths[2:]...)
	if len(bad) > 0 {
		return opt, false, errors.New("unrecognized arguments: " + strings.Join(bad, " "))
	}
	opt.From, opt.To = paths[0], paths[1]
	if u {
		opt.Format = "unified"
	} else if n {
		opt.Format = "ndiff"
	} else if m {
		opt.Format = "html"
	}
	return opt, false, nil
}

// Lines mimics text-mode universal newline handling while retaining terminators.
func Lines(text string) []string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func date(t time.Time) string {
	t = time.Unix(0, int64Round(t.UnixNano())).Local()
	fmtTime := "2006-01-02T15:04:05"
	if t.Nanosecond() != 0 {
		fmtTime += ".000000"
	}
	return t.Format(fmtTime + "-07:00")
}

func int64Round(ns int64) int64 { return time.Duration(ns).Round(time.Microsecond).Nanoseconds() }

func diagnostic(path string, err error) string {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Sprintf("FileNotFoundError: [Errno 2] No such file or directory: '%s'", path)
	}
	if errors.Is(err, os.ErrPermission) {
		return fmt.Sprintf("PermissionError: [Errno 13] Permission denied: '%s'", path)
	}
	return err.Error()
}

func Run(args []string, out, stderr io.Writer) int {
	opt, h, err := Parse(args)
	if h {
		fmt.Fprint(out, help)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s\ndiff.py: error: %s\n", strings.SplitN(help, "\n", 2)[0], err)
		return 2
	}
	var dates [2]string
	var info [2]os.FileInfo
	paths := []string{opt.From, opt.To}
	for i, p := range paths {
		info[i], err = os.Stat(p)
		if err != nil {
			fmt.Fprintln(stderr, diagnostic(p, err))
			return 1
		}
		dates[i] = date(info[i].ModTime())
	}
	var lines [2][]string
	for i, p := range paths {
		if info[i].IsDir() {
			fmt.Fprintf(stderr, "IsADirectoryError: [Errno 21] Is a directory: '%s'\n", p)
			return 1
		}
		if !info[i].Mode().IsRegular() {
			fmt.Fprintln(stderr, "expected regular file:", p)
			return 1
		}
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(stderr, diagnostic(p, err))
			return 1
		}
		if !utf8.Valid(data) {
			fmt.Fprintln(stderr, "UnicodeDecodeError: invalid UTF-8 in", p)
			return 1
		}
		lines[i] = Lines(string(data))
	}
	opt.FromDate, opt.ToDate = dates[0], dates[1]
	if _, err = io.WriteString(out, render.Format(lines[0], lines[1], opt)); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
