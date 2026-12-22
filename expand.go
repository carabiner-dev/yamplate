// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// variableRegex matches a variable reference. Its first group captures the
// dollar sign that escapes the reference, the second the variable name.
//
// It is compiled at initialization: a lazy nil-check assignment would be a
// data race when decoders run in concurrent goroutines.
var variableRegex = regexp.MustCompile(`(\$?)\$\{\s*([-A-Z0-9a-z_]+)\s*\}`)

// Expansion is the result of expanding the variables of a string.
type Expansion struct {
	// Value is the string with its variables replaced. References to unknown
	// variables are left as written.
	Value string

	// Unknown lists the referenced variables that have no entry in the
	// substitution table, in order of first appearance.
	Unknown []string

	// Empty lists the referenced variables defined as an empty string, in
	// order of first appearance.
	Empty []string
}

// Err returns an error naming the unknown variables, nil when every
// referenced variable was defined.
func (e *Expansion) Err() error {
	return errors.Join(e.unknownErrors()...)
}

// unknownErrors returns one error for each unknown variable.
func (e *Expansion) unknownErrors() []error {
	errs := make([]error, 0, len(e.Unknown))
	for _, name := range e.Unknown {
		errs = append(errs, fmt.Errorf("no variable substitution defined for %q", name))
	}
	return errs
}

// Expand replaces the variable references in s (${NAME}) with their values in
// vars. The string is read once: a substituted value is never expanded again.
//
// A reference escaped with a second dollar sign ($${NAME}) is not a variable,
// it is written out without the extra dollar sign.
//
// Expand never fails. The expansion reports the variables it could not find
// and those that are empty, leaving the caller to decide what they mean.
func Expand(s string, vars map[string]string) *Expansion {
	ret := &Expansion{}
	var b strings.Builder
	last := 0
	for _, m := range variableRegex.FindAllStringSubmatchIndex(s, -1) {
		b.WriteString(s[last:m[0]])
		last = m[1]

		// An escaped reference: drop the escaping dollar sign.
		if m[3] > m[2] {
			b.WriteString(s[m[3]:m[1]])
			continue
		}

		name := s[m[4]:m[5]]
		value, ok := vars[name]
		switch {
		case !ok:
			if !slices.Contains(ret.Unknown, name) {
				ret.Unknown = append(ret.Unknown, name)
			}
			b.WriteString(s[m[0]:m[1]])
		case value == "":
			if !slices.Contains(ret.Empty, name) {
				ret.Empty = append(ret.Empty, name)
			}
		default:
			b.WriteString(value)
		}
	}
	b.WriteString(s[last:])
	ret.Value = b.String()
	return ret
}

// Variables returns the names of the variables referenced in s, in order of
// first appearance. Escaped references are not variables.
func Variables(s string) []string {
	names := []string{}
	for _, m := range variableRegex.FindAllStringSubmatch(s, -1) {
		if m[1] != "" || slices.Contains(names, m[2]) {
			continue
		}
		names = append(names, m[2])
	}
	return names
}
