// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"bufio"
	"errors"
	"io"
)

// expandingReader reads its source line by line, expanding the variables of
// each line as it is read. Lines are expanded in the goroutine that reads, so
// the reader needs no synchronization, and they have no length limit.
type expandingReader struct {
	src *bufio.Reader

	// opts points to the options of the decoder using the reader, which may
	// be set after the decoder is created.
	opts *Options

	// pending is the part of the last expanded line not yet read.
	pending []byte

	// errs collects the errors of the unknown variables found so far.
	errs []error

	// err is the error that ended the source, io.EOF at its end.
	err error
}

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

		// ReadString returns the data it read together with the error that
		// stopped it: the last line of a source has no line break.
		line, err := r.src.ReadString('\n')
		r.err = err
		if line == "" {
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

// takeErrors returns the errors of the unknown variables found since the last
// call, each one once.
func (r *expandingReader) takeErrors() []error {
	errs := dedupeErrors(r.errs)
	r.errs = nil
	return errs
}

// expand reads all of in, returning it with its variables expanded.
func expand(in io.Reader, opts *Options) ([]byte, error) {
	r := newExpandingReader(in, opts)
	out, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return out, errors.Join(r.takeErrors()...)
}
