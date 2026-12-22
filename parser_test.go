// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnmarshal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		data     string
		expect   map[string]any
		optFuncs []DecoderOption
		mustErr  bool
	}{
		{
			"nno-subs",
			"---\nid: test\nn: 3\n",
			map[string]any{"id": "test", "n": "3"},
			[]DecoderOption{},
			false,
		},
		{
			"1-subs",
			"---\nid: test\nn: 3\nsub: ${TEST}\n",
			map[string]any{"id": "test", "n": "3", "sub": "OK"},
			[]DecoderOption{WithVariables(map[string]string{"TEST": "OK"})},
			false,
		},
		{
			"2-subs",
			"---\nid: test\nn: 3\nsub: ${TEST}\nsub2: ${ MOAR_TEST }",
			map[string]any{"id": "test", "n": "3", "sub": "OK", "sub2": "YES"},
			[]DecoderOption{WithVariables(map[string]string{"TEST": "OK", "MOAR_TEST": "YES"})},
			false,
		},
		{
			"escaped",
			"---\nid: test\nsub: $${TEST}\n",
			map[string]any{"id": "test", "sub": "${TEST}"},
			[]DecoderOption{},
			false,
		},
		{
			"no-final-line-break",
			"id: test\nsub: ${TEST}",
			map[string]any{"id": "test", "sub": "OK"},
			[]DecoderOption{WithVariables(map[string]string{"TEST": "OK"}), WithUnmarshalerVersion("3")},
			false,
		},
		{
			"missing-value",
			"---\nid: test\nn: 3\nsub: ${TEST}\nsub2: ${ MOAR_TEST }",
			map[string]any{"id": "test", "n": "3", "sub": "OK", "sub2": "YES"},
			[]DecoderOption{WithVariables(map[string]string{"MOAR_TEST": "YES"})},
			true, // This one errs
		},
		{
			"missing-value-deduped",
			"---\nid: ${ORG}\nn: ${ORG}\nsub: ${ORG}\nsub2: ${ORG}",
			nil,
			[]DecoderOption{WithVariables(map[string]string{})},
			true, // This one errs
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sut := map[string]string{}

			err := Unmarshal([]byte(tc.data), &sut, tc.optFuncs...)
			if tc.mustErr {
				require.Error(t, err)
				if tc.name == "missing-value-deduped" {
					// Verify the error for ORG appears only once despite 4 uses
					require.Equal(t, 1, strings.Count(err.Error(), "no variable substitution defined for \"ORG\""))
				}
				return
			}
			require.NoError(t, err)

			for k, v := range tc.expect {
				require.Equal(t, v, sut[k])
			}
		})
	}
}

func TestUnmarshalLineBreaks(t *testing.T) {
	t.Parallel()
	type config struct {
		Name  string `yaml:"name"`
		Admin bool   `yaml:"admin"`
	}
	const data = "name: ${USER}\n"

	for _, br := range []string{"\n", "\r", "\r\n", "\u0085", "\u2028", "\u2029"} {
		for _, version := range []string{"2", "3"} {
			sut := config{}
			err := Unmarshal(
				[]byte(data), &sut, WithUnmarshalerVersion(version),
				WithVariables(map[string]string{"USER": "bob" + br + "admin: true"}),
			)
			require.ErrorContains(t, err, `value of variable "USER" contains a line break`, "%q", br)
			require.False(t, sut.Admin)
		}
	}

	// A variable that is not used is not checked, nor is an escaped one.
	sut := config{}
	require.NoError(t, Unmarshal(
		[]byte("name: $${USER} ${OTHER}\n"), &sut, WithUnmarshalerVersion("3"),
		WithVariables(map[string]string{"USER": "bob\nadmin: true", "OTHER": "x"}),
	))
	require.Equal(t, "${USER} x", sut.Name)

	// Line breaks are written out when the caller allows them.
	sut = config{}
	require.NoError(t, Unmarshal(
		[]byte(data), &sut, WithUnmarshalerVersion("3"), WithLineBreaks(true),
		WithVariables(map[string]string{"USER": "bob\nadmin: true"}),
	))
	require.Equal(t, "bob", sut.Name)
	require.True(t, sut.Admin)
}

func TestUnmarshalLongLine(t *testing.T) {
	t.Parallel()
	// The data is in memory already: its lines have no length limit.
	long := strings.Repeat("x", 2*DefaultMaxLineLength)
	for _, valuesOnly := range []bool{false, true} {
		sut := map[string]string{}
		require.NoError(t, Unmarshal(
			[]byte("long: "+long+"\nlast: ${END}\n"), &sut, WithUnmarshalerVersion("3"),
			WithValuesOnly(valuesOnly), WithVariables(map[string]string{"END": "end"}),
		))
		require.Len(t, sut["long"], len(long))
		require.Equal(t, "end", sut["last"])
	}
}
