// Command deltapatch writes only to a fresh path after complete validation.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/neliusmaina1905/deltalab/patch"
	"io"
	"os"
)

func read(path string, n int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("expected regular file")
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(n)+1))
	if len(b) > n {
		return nil, errors.New("file too large")
	}
	return b, err
}

func create(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func run(args []string) error {
	if len(args) != 4 {
		return errors.New("usage: deltapatch make OLD NEW PATCH | apply OLD PATCH OUT | reverse NEW PATCH OUT")
	}
	src, err := read(args[1], patch.MaxBytes)
	if err != nil {
		return err
	}
	switch args[0] {
	case "make":
		dst, err := read(args[2], patch.MaxBytes)
		if err != nil {
			return err
		}
		doc, err := patch.Build(src, dst)
		if err != nil {
			return err
		}
		data, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		return create(args[3], append(data, '\n'))
	case "apply", "reverse":
		raw, err := read(args[2], patch.MaxDocument)
		if err != nil {
			return err
		}
		doc, err := patch.Decode(raw)
		if err != nil {
			return err
		}
		result, err := doc.Apply(src, args[0] == "reverse")
		if err != nil {
			return err
		}
		return create(args[3], result)
	default:
		return errors.New("unknown patch action")
	}
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
