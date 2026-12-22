// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpand(t *testing.T) {
	t.Parallel()
	vars := map[string]string{
		"PLANET": "World",
		"GREET":  "Hello",
		"NESTED": "${PLANET}",
		"TAG":    "",
	}
	for _, tc := range []struct {
		name    string
		line    string
		expect  string
		unknown []string
		empty   []string
	}{
		{"no-subs", "no substitutions here", "no substitutions here", nil, nil},
		{"1-sub", "Hello, ${PLANET}!", "Hello, World!", nil, nil},
		{"2-subs", "${ GREET }, ${PLANET}!", "Hello, World!", nil, nil},
		{"repeated", "${PLANET} ${PLANET}", "World World", nil, nil},
		{"mixed-case-name", "${Planet}", "${Planet}", []string{"Planet"}, nil},
		{"no-dollar", "Hello, {PLANET}!", "Hello, {PLANET}!", nil, nil},
		{"value-not-expanded-again", "${NESTED} ${PLANET}", "${PLANET} World", nil, nil},
		{"unknown", "${GREET}, ${NAME}!", "Hello, ${NAME}!", []string{"NAME"}, nil},
		{"unknown-deduped", "${NAME} ${OTHER} ${NAME}", "${NAME} ${OTHER} ${NAME}", []string{"NAME", "OTHER"}, nil},
		{"empty", "releases/tag/${TAG}", "releases/tag/", nil, []string{"TAG"}},
		{"empty-deduped", "${TAG}${TAG}", "", nil, []string{"TAG"}},
		{"escaped", "Hello, $${PLANET}!", "Hello, ${PLANET}!", nil, nil},
		{"escaped-spaces", "$${ PLANET }", "${ PLANET }", nil, nil},
		{"escaped-unknown", "$${NAME}", "${NAME}", nil, nil},
		{"escaped-and-sub", "$${PLANET} is ${PLANET}", "${PLANET} is World", nil, nil},
		{"dollar-before-escape", "$$${PLANET}", "$${PLANET}", nil, nil},
		{"lone-dollars", "cost: $5 or $$5 ${", "cost: $5 or $$5 ${", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := Expand(tc.line, vars)
			require.Equal(t, tc.expect, res.Value)
			require.Equal(t, tc.unknown, res.Unknown)
			require.Equal(t, tc.empty, res.Empty)
			if len(tc.unknown) == 0 {
				require.NoError(t, res.Err())
				return
			}
			require.Error(t, res.Err())
			for _, name := range tc.unknown {
				require.ErrorContains(t, res.Err(), `"`+name+`"`)
			}
		})
	}
}

func TestExpandNilVariables(t *testing.T) {
	t.Parallel()
	res := Expand("${ONE} and $${TWO}", nil)
	require.Equal(t, "${ONE} and ${TWO}", res.Value)
	require.Equal(t, []string{"ONE"}, res.Unknown)
}

func TestVariables(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		line   string
		expect []string
	}{
		{"no-subs", " Just a line", []string{}},
		{"1-sub", ` Just a line ${HALO}`, []string{"HALO"}},
		{"1-sub-spaces", ` Just a line ${ HALO }`, []string{"HALO"}},
		{"1-sub-mixedcase", ` Just a line ${ Halo }`, []string{"Halo"}},
		{"2-subs", ` Just a line ${HALO} ${ BYE }`, []string{"HALO", "BYE"}},
		{"deduped", `${HALO} ${BYE} ${HALO}`, []string{"HALO", "BYE"}},
		{"no-dollar", ` Just a line {HALO} `, []string{}},
		{"numbers", `lana: ${LINE2}`, []string{"LINE2"}},
		{"escaped", `$${HALO} ${BYE}`, []string{"BYE"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.expect, Variables(tc.line))
		})
	}
}
