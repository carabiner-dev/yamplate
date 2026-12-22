// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// lineBreaks are the characters YAML reads as the end of a line: line feed,
// carriage return, next line, line separator and paragraph separator.
const lineBreaks = "\n\r\u0085\u2028\u2029"

// expandingReader reads its source line by line, expanding the variables of
// each line as it is read. Lines are expanded in the goroutine that reads, so
// the reader needs no synchronization.
type expandingReader struct {
	src *bufio.Reader

	// opts points to the options of the decoder using the reader, which may
	// be set after the decoder is created.
	opts *Options

	// pending is the part of the last expanded line not yet read.
	pending []byte

	// errs collects the errors of the variables read so far: those that
	// are unknown and those whose value is not allowed.
	errs []error

	// err is the error that ended the source, io.EOF at its end.
	err error

	// unlimited reads lines of any length, whatever the options say.
	unlimited bool
}

// ErrLineTooLong is the error of a decoder that reads a line longer than
// Options.MaxLineLength.
var ErrLineTooLong = errors.New("line is longer than the maximum line length")

func newExpandingReader(src io.Reader, opts *Options) *expandingReader {
	return &expandingReader{
		src:  bufio.NewReader(src),
		opts: opts,
	}
}

// Read implements io.Reader.
func (r *expandingReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	for len(r.pending) == 0 {
		if r.err != nil {
			return 0, r.err
		}

		// A line comes together with the error that stopped the read: the
		// last line of a source has no line break.
		line, err := r.readLine()
		r.err = err
		if line == "" {
			continue
		}

		// Values are expanded after parsing: pass the source on as it is.
		if r.opts.ValuesOnly {
			r.pending = []byte(line)
			continue
		}

		// A line using a value that is not allowed is passed on as written.
		if errs := r.checkValues(line); len(errs) > 0 {
			r.errs = append(r.errs, errs...)
			r.pending = []byte(line)
			continue
		}

		expanded := Expand(line, r.opts.Variables)
		r.errs = append(r.errs, expanded.unknownErrors()...)
		r.pending = []byte(expanded.Value)
	}

	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

// readLine reads the source up to and including the next line feed. It stops
// with ErrLineTooLong, and no data, at a line longer than the options allow:
// a source that never ends its line would otherwise be read into memory
// without bound.
func (r *expandingReader) readLine() (string, error) {
	limit := r.opts.MaxLineLength
	if limit == 0 {
		limit = DefaultMaxLineLength
	}

	var line []byte
	for {
		// ReadSlice returns at most a buffer of data, with ErrBufferFull
		// when the line goes on.
		chunk, err := r.src.ReadSlice('\n')
		line = append(line, chunk...)
		if !r.unlimited && limit > 0 && len(line) > limit {
			return "", fmt.Errorf("%w (%d bytes)", ErrLineTooLong, limit)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return string(line), err
		}
	}
}

// checkValues returns an error for each variable of the line whose value has
// a line break, unless the options allow them. Written into the text, such a
// value would continue on a line of its own, where it can add keys to the
// document.
func (r *expandingReader) checkValues(line string) []error {
	if r.opts.AllowLineBreaks {
		return nil
	}
	var errs []error
	for _, name := range Variables(line) {
		if strings.ContainsAny(r.opts.Variables[name], lineBreaks) {
			errs = append(errs, fmt.Errorf("value of variable %q contains a line break", name))
		}
	}
	return errs
}

// takeErrors returns the errors found since the last call (unknown variables,
// values that are not allowed), each one once.
func (r *expandingReader) takeErrors() []error {
	errs := dedupeErrors(r.errs)
	r.errs = nil
	return errs
}

// expand reads all of in, returning it with its variables expanded.
func expand(in io.Reader, opts *Options) ([]byte, error) {
	r := newExpandingReader(in, opts)
	// The data to expand is in memory already.
	r.unlimited = true
	out, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return out, errors.Join(r.takeErrors()...)
}
