// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		yaml    string
		mustErr bool
		eval    func(*testing.T, map[string]any)
		opts    Options
	}{
		{
			"no-subs",
			`---
id: Si
lana: "no"
`, false, func(t *testing.T, a map[string]any) {
				require.Equal(t, "Si", a["id"])
				require.Equal(t, "no", a["lana"])

				fmt.Printf("\nDecoded es:\n%+v\n\n", a)
			},
			Options{},
		},
		{
			"1-sub",
			`---
id: ${VAL}
lana: "no"
`, false, func(t *testing.T, a map[string]any) {
				require.Equal(t, "chido1", a["id"])
				require.Equal(t, "no", a["lana"])

				fmt.Printf("\nDecoded es:\n%+v\n\n", a)
			},
			Options{
				Variables: map[string]string{
					"VAL": "chido1",
				},
			},
		},
		{
			"2-subs-same-line",
			`---
id: ${VAL}.${OTHER}
lana: "no"
`, false, func(t *testing.T, a map[string]any) {
				require.Equal(t, "chido1.com", a["id"])
				require.Equal(t, "no", a["lana"])

				fmt.Printf("\nDecoded es:\n%+v\n\n", a)
			},
			Options{
				Variables: map[string]string{
					"VAL":   "chido1",
					"OTHER": "com",
				},
			},
		},
		{
			"2-subs-different-lines",
			`---
id: ${VAL}
lana: ${LINE2}
`, false, func(t *testing.T, a map[string]any) {
				fmt.Printf("\nDecoded es:\n%+v\n\n", a)

				require.Equal(t, "chido1", a["id"])
				require.Equal(t, "oooy!", a["lana"])
			},
			Options{
				Variables: map[string]string{
					"VAL":   "chido1",
					"LINE2": `"oooy!"`,
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dec2 := NewDecoder(bytes.NewReader([]byte(tc.yaml)))
			dec2.Options = tc.opts
			a := map[string]any{}
			err := dec2.Decode(&a)
			if tc.mustErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tc.eval(t, a)
		})
	}
}

func TestDecodeDeduplicatesErrors(t *testing.T) {
	t.Parallel()
	yaml := "---\na: ${ORG}\nb: ${ORG}\nc: ${ORG}\nd: ${ORG}\n"
	dec := NewDecoder(bytes.NewReader([]byte(yaml)))
	dec.Options = Options{Variables: map[string]string{}}
	a := map[string]any{}
	err := dec.Decode(&a)
	require.Error(t, err)
	require.Equal(t, 1, strings.Count(err.Error(), `no variable substitution defined for "ORG"`))
}

func TestDecodeStream(t *testing.T) {
	t.Parallel()
	dec := NewDecoderV3(strings.NewReader("---\nid: ${ONE}\n---\nid: ${TWO}\n"))
	dec.Options = Options{Variables: map[string]string{"ONE": "first", "TWO": "second"}}

	for _, expect := range []string{"first", "second"} {
		doc := map[string]string{}
		require.NoError(t, dec.Decode(&doc))
		require.Equal(t, expect, doc["id"])
	}
	require.ErrorIs(t, dec.Decode(&map[string]string{}), io.EOF)
}

func TestDecodeLongLine(t *testing.T) {
	t.Parallel()
	// A line longer than the 64 KB a bufio.Scanner takes.
	long := strings.Repeat("x", 200*1024)
	dec := NewDecoder(strings.NewReader("---\nlong: " + long + "${END}\nlast: ${END}"))
	dec.Options = Options{Variables: map[string]string{"END": "end"}}

	doc := map[string]string{}
	require.NoError(t, dec.Decode(&doc))
	require.Equal(t, long+"end", doc["long"])
	require.Equal(t, "end", doc["last"])
}

// failingReader returns its data and then an error that is not io.EOF.
type failingReader struct {
	data io.Reader
	err  error
}

func (f *failingReader) Read(p []byte) (int, error) {
	n, err := f.data.Read(p)
	if errors.Is(err, io.EOF) {
		return n, f.err
	}
	return n, err
}

func TestDecodeReadError(t *testing.T) {
	t.Parallel()
	errBroken := errors.New("broken source")
	dec := NewDecoder(&failingReader{strings.NewReader("---\nid: ${VAL}\n"), errBroken})
	dec.Options = Options{Variables: map[string]string{"VAL": "x"}}
	// The yaml decoder reports the error of its input without wrapping it.
	require.ErrorContains(t, dec.Decode(&map[string]string{}), errBroken.Error())
}

func TestDecodeInvalidYaml(t *testing.T) {
	t.Parallel()
	// The decoder gives up on the first line and never reads the rest.
	dec := NewDecoder(strings.NewReader("{ ${VAL}\n" + strings.Repeat("id: x\n", 100000)))
	dec.Options = Options{Variables: map[string]string{"VAL": "]"}}
	require.Error(t, dec.Decode(&map[string]string{}))
}

func TestDecodersDoNotShareVariables(t *testing.T) {
	t.Parallel()
	first := NewDecoderV3(strings.NewReader("a: 1\n"))
	first.Options.Variables["SECRET"] = "s3cr3t"

	second := NewDecoderV3(strings.NewReader("leak: ${SECRET}\n"))
	require.Empty(t, second.Options.Variables)
	err := second.Decode(&map[string]string{})
	require.ErrorContains(t, err, `no variable substitution defined for "SECRET"`)

	require.Empty(t, NewDecoder(strings.NewReader("")).Options.Variables)
}

func TestDecodeLineBreaks(t *testing.T) {
	t.Parallel()
	vars := map[string]string{"USER": "bob\nadmin: true"}

	dec := NewDecoderV3(strings.NewReader("name: ${USER}\nother: ${USER}\n"))
	dec.Options.Variables = vars
	doc := map[string]any{}
	err := dec.Decode(&doc)
	require.ErrorContains(t, err, `value of variable "USER" contains a line break`)
	require.Equal(t, 1, strings.Count(err.Error(), "line break"))
	require.NotContains(t, doc, "admin")

	dec = NewDecoderV3(strings.NewReader("name: ${USER}\n"))
	dec.Options.Variables = vars
	dec.Options.AllowLineBreaks = true
	doc = map[string]any{}
	require.NoError(t, dec.Decode(&doc))
	require.Equal(t, true, doc["admin"])
}

func TestDecodeMaxLineLength(t *testing.T) {
	t.Parallel()
	doc := func(length int) string {
		return "---\nlong: " + strings.Repeat("x", length) + "\nlast: ${END}\n"
	}
	vars := map[string]string{"END": "end"}

	for _, tc := range []struct {
		name    string
		length  int
		limit   int
		values  bool
		mustErr bool
	}{
		{"default-under", DefaultMaxLineLength - 100, 0, false, false},
		{"default-over", DefaultMaxLineLength + 1, 0, false, true},
		{"default-over-values-only", DefaultMaxLineLength + 1, 0, true, true},
		{"custom-under", 100, 200, false, false},
		{"custom-over", 300, 200, false, true},
		{"no-limit", 2 * DefaultMaxLineLength, -1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dec := NewDecoderV3(strings.NewReader(doc(tc.length)))
			dec.Options.Variables = vars
			dec.Options.MaxLineLength = tc.limit
			dec.Options.ValuesOnly = tc.values

			out := map[string]string{}
			err := dec.Decode(&out)
			if tc.mustErr {
				// The yaml decoder reports the error of its input
				// without wrapping it.
				require.ErrorContains(t, err, ErrLineTooLong.Error())
				return
			}
			require.NoError(t, err)
			require.Len(t, out["long"], tc.length)
			require.Equal(t, "end", out["last"])
		})
	}
}

// endlessReader is a source that never ends its line.
type endlessReader struct{ read int }

func (e *endlessReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	e.read += len(p)
	return len(p), nil
}

func TestDecodeEndlessLine(t *testing.T) {
	t.Parallel()
	src := &endlessReader{}
	dec := NewDecoder(src)
	require.ErrorContains(t, dec.Decode(&map[string]string{}), ErrLineTooLong.Error())
	// The decoder gave up soon after the limit.
	require.Less(t, src.read, 2*DefaultMaxLineLength)
}
