// Package patch encodes reversible deltas over LF-delimited binary records.
// Hashes detect accidental divergence. They do not authenticate the sender.
package patch

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/neliusmaina1905/deltalab/matcher"
)

const (
	MaxBytes    = 16 << 20
	MaxDocument = 64 << 20
	MaxCells    = 25_000_000
	MaxRecords  = 250000
)

type Change struct {
	Keep int    `json:"keep_bytes"`
	Old  []byte `json:"old,omitempty"`
	New  []byte `json:"new,omitempty"`
}

type Document struct {
	Version int      `json:"version"`
	Before  string   `json:"before_sha256"`
	After   string   `json:"after_sha256"`
	Changes []Change `json:"changes"`
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func records(b []byte) ([]string, error) {
	if len(b) > MaxBytes {
		return nil, errors.New("input exceeds byte budget")
	}
	if bytes.Count(b, []byte{'\n'}) >= MaxRecords {
		return nil, errors.New("too many records")
	}
	lines := strings.SplitAfter(string(b), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}

func Build(old, next []byte) (Document, error) {
	a, err := records(old)
	if err != nil {
		return Document{}, err
	}
	b, err := records(next)
	if err != nil {
		return Document{}, err
	}
	if len(a) > MaxCells/max(1, len(b)) {
		return Document{}, errors.New("exact alignment exceeds cell budget")
	}
	d := Document{1, digest(old), digest(next), []Change{}}
	keep := 0
	for _, op := range matcher.Script(len(a), len(b), matcher.Exact(a, b)) {
		if op.Kind == "equal" {
			for _, s := range a[op.I:op.J] {
				keep += len(s)
			}
		} else {
			d.Changes = append(d.Changes, Change{keep, []byte(strings.Join(a[op.I:op.J], "")), []byte(strings.Join(b[op.K:op.L], ""))})
			keep = 0
		}
	}
	return d, nil
}

func Decode(raw []byte) (Document, error) {
	var d Document
	if len(raw) > MaxDocument {
		return d, errors.New("document exceeds byte budget")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return d, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return d, errors.New("unexpected trailing patch data")
	}
	return d, nil
}

// Apply validates both endpoints before returning any bytes. Equal gaps are
// addressed relative to the previous replacement in either direction.
func (d Document) Apply(src []byte, reverse bool) ([]byte, error) {
	if d.Version != 1 || len(d.Changes) > MaxRecords || len(src) > MaxBytes {
		return nil, errors.New("unsupported version or size")
	}
	from, to := d.Before, d.After
	if reverse {
		from, to = to, from
	}
	if digest(src) != from {
		return nil, errors.New("input digest mismatch")
	}
	var buf bytes.Buffer
	pos := 0
	for i, change := range d.Changes {
		old, next := change.Old, change.New
		if reverse {
			old, next = next, old
		}
		if change.Keep < 0 || change.Keep > len(src)-pos || bytes.Equal(old, next) {
			return nil, fmt.Errorf("invalid span %d", i)
		}
		end := pos + change.Keep
		if !bytes.HasPrefix(src[end:], old) {
			return nil, fmt.Errorf("old payload mismatch in change %d", i)
		}
		if change.Keep > MaxBytes-buf.Len() || len(next) > MaxBytes-buf.Len()-change.Keep {
			return nil, errors.New("output exceeds budget")
		}
		buf.Write(src[pos:end])
		buf.Write(next)
		pos = end + len(old)
	}
	if len(src)-pos > MaxBytes-buf.Len() {
		return nil, errors.New("tail exceeds budget")
	}
	buf.Write(src[pos:])
	if digest(buf.Bytes()) != to {
		return nil, errors.New("result digest mismatch")
	}
	return buf.Bytes(), nil
}
