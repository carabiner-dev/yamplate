// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type valuesConfig struct {
	Name  string            `yaml:"name"`
	Admin bool              `yaml:"admin"`
	Port  int               `yaml:"port"`
	URL   string            `yaml:"url"`
	User  map[string]any    `yaml:"user"`
	List  []string          `yaml:"list"`
	Keys  map[string]string `yaml:"keys"`
	Alias string            `yaml:"alias"`
}

// hostile are values that change the document when written into its text.
var hostile = []string{
	"bob\nadmin: true",
	"bob, admin: true",
	"bob #",
	"[a, b]",
	"{a: b}",
	"&anchor x",
	"*alias",
	"!!binary x",
	"a: b",
	"'",
	`"`,
	"- x",
	"| x",
}

func TestValuesOnly(t *testing.T) {
	t.Parallel()
	const data = `# A comment naming ${NOT_DEFINED} is not expanded
name: ${USER}
url: https://${USER}/api
user: {name: "${USER}"}
list:
  - ${USER}
  - &second 'x${USER}'
alias: *second
keys:
  ${KEY}: ${USER}
port: ${PORT}
`
	for _, value := range hostile {
		for _, strict := range []bool{false, true} {
			dec := NewDecoderV3(strings.NewReader(data))
			dec.Options.Variables = map[string]string{"USER": value, "PORT": "8080"}
			dec.Options.ValuesOnly = true
			dec.KnownFields(strict)

			sut := valuesConfig{}
			require.NoError(t, dec.Decode(&sut), "%q strict=%v", value, strict)
			require.Equal(t, valuesConfig{
				Name:  value,
				Port:  8080,
				URL:   "https://" + value + "/api",
				User:  map[string]any{"name": value},
				List:  []string{value, "x" + value},
				Keys:  map[string]string{"${KEY}": value},
				Alias: "x" + value,
			}, sut, "%q strict=%v", value, strict)
		}
	}
}

func TestValuesOnlyUnmarshal(t *testing.T) {
	t.Parallel()
	for _, value := range hostile {
		sut := valuesConfig{}
		require.NoError(t, Unmarshal(
			[]byte("name: ${USER}\nuser: {name: '${USER}'}\n"), &sut,
			WithUnmarshalerVersion("3"), WithValuesOnly(true),
			WithVariables(map[string]string{"USER": value}),
		))
		require.Equal(t, valuesConfig{Name: value, User: map[string]any{"name": value}}, sut)
	}

	// Empty data decodes to nothing.
	sut := valuesConfig{}
	require.NoError(t, Unmarshal([]byte(""), &sut, WithUnmarshalerVersion("3"), WithValuesOnly(true)))
	require.Equal(t, valuesConfig{}, sut)
}

func TestValuesOnlyTypes(t *testing.T) {
	t.Parallel()
	sut := map[string]any{}
	require.NoError(t, Unmarshal(
		[]byte("plain: ${N}\nquoted: \"${N}\"\nmixed: ${N}${N}\nbool: ${B}\ntext: v${N}\nescaped: $${N}\nuntouched: 12\n"+
			"empty: ${E}\nempty-quoted: '${E}'\n"),
		&sut, WithUnmarshalerVersion("3"), WithValuesOnly(true),
		WithVariables(map[string]string{"N": "1", "B": "true", "E": ""}),
	))
	require.Equal(t, map[string]any{
		"plain":     1,
		"quoted":    "1",
		"mixed":     11,
		"bool":      true,
		"text":      "v1",
		"escaped":   "${N}",
		"untouched": 12,
		// As a key with nothing after it, an empty plain value is null.
		"empty":        nil,
		"empty-quoted": "",
	}, sut)
}

func TestValuesOnlyErrors(t *testing.T) {
	t.Parallel()
	opts := []DecoderOption{WithUnmarshalerVersion("3"), WithValuesOnly(true)}

	// Unknown variables are reported once each.
	err := Unmarshal([]byte("a: ${ORG}\nb: ['${ORG}', '${REPO}']\n"), &map[string]any{}, opts...)
	require.ErrorContains(t, err, `no variable substitution defined for "REPO"`)
	require.Equal(t, 1, strings.Count(err.Error(), `no variable substitution defined for "ORG"`))

	// A reference in a flow collection has to be quoted: its braces are
	// those of a flow mapping.
	require.Error(t, Unmarshal(
		[]byte("a: [${ORG}]\n"), &map[string]any{}, WithUnmarshalerVersion("3"),
		WithValuesOnly(true), WithVariables(map[string]string{"ORG": "x"}),
	))

	// Invalid YAML is the parser's error.
	require.Error(t, Unmarshal([]byte("a: [\n"), &map[string]any{}, opts...))

	// The yaml.v2 decoders cannot decode values only.
	require.ErrorIs(t, Unmarshal([]byte("a: 1\n"), &map[string]any{}, WithValuesOnly(true)), errValuesOnlyVersion)
	dec2 := NewDecoder(strings.NewReader("a: 1\n"))
	dec2.Options.ValuesOnly = true
	require.ErrorIs(t, dec2.Decode(&map[string]any{}), errValuesOnlyVersion)
}

func TestValuesOnlyKnownFields(t *testing.T) {
	t.Parallel()
	type small struct {
		Name string `yaml:"name"`
	}
	vars := map[string]string{"USER": "bob"}

	dec := NewDecoderV3(strings.NewReader("name: ${USER}\nother: 1\n"))
	dec.Options.Variables = vars
	dec.Options.ValuesOnly = true
	dec.KnownFields(true)
	require.ErrorContains(t, dec.Decode(&small{}), "field other not found")

	// In the text mode, the setting reaches the yaml decoder as before.
	dec = NewDecoderV3(strings.NewReader("name: ${USER}\nother: 1\n"))
	dec.Options.Variables = vars
	dec.KnownFields(true)
	require.ErrorContains(t, dec.Decode(&small{}), "field other not found")
}

func TestValuesOnlyStream(t *testing.T) {
	t.Parallel()
	dec := NewDecoderV3(strings.NewReader("---\nid: ${ONE}\n---\nid: ${TWO}\n"))
	dec.Options.Variables = map[string]string{"ONE": "first", "TWO": "second"}
	dec.Options.ValuesOnly = true

	for _, expect := range []string{"first", "second"} {
		doc := map[string]string{}
		require.NoError(t, dec.Decode(&doc))
		require.Equal(t, expect, doc["id"])
	}
	require.ErrorIs(t, dec.Decode(&map[string]string{}), io.EOF)
}
