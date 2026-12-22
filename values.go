// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"bytes"
	"errors"

	yaml3 "gopkg.in/yaml.v3"
)

// errValuesOnlyVersion is returned when values-only substitution is asked of
// the yaml.v2 decoders, which cannot read a document into nodes.
var errValuesOnlyVersion = errors.New("values-only substitution needs yaml.v3")

// decodeValues decodes a document that was parsed without substitutions into
// out, expanding the variables in its values on the way: the document is
// parsed first, so a value is data and never YAML.
//
// When knownFields is set, keys of the document with no field in out are an
// error, as in a yaml.v3 decoder set to KnownFields.
func decodeValues(doc *yaml3.Node, out any, opts *Options, knownFields bool) error {
	// An empty document: there is nothing to decode.
	if doc.Kind == 0 {
		return nil
	}

	if errs := expandNode(doc, opts.Variables); len(errs) > 0 {
		return errors.Join(dedupeErrors(errs)...)
	}

	if !knownFields {
		return doc.Decode(out)
	}

	// A node has no strict decoding: write the expanded document out and
	// read it again with a decoder that does.
	data, err := yaml3.Marshal(doc)
	if err != nil {
		return err
	}
	dec := yaml3.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	return dec.Decode(out)
}

// expandNode expands the variables in the scalar values under n, returning
// an error for each unknown variable. Mapping keys and comments are never
// expanded.
func expandNode(n *yaml3.Node, vars map[string]string) []error {
	var errs []error
	switch n.Kind {
	case yaml3.ScalarNode:
		return expandScalar(n, vars)
	case yaml3.MappingNode:
		// The content of a mapping alternates keys and values.
		for i := 1; i < len(n.Content); i += 2 {
			errs = append(errs, expandNode(n.Content[i], vars)...)
		}
	case yaml3.DocumentNode, yaml3.SequenceNode:
		for _, child := range n.Content {
			errs = append(errs, expandNode(child, vars)...)
		}
	case yaml3.AliasNode:
		// The node an alias points to is expanded where it is anchored.
	}
	return errs
}

// expandScalar expands the variables in a scalar value.
func expandScalar(n *yaml3.Node, vars map[string]string) []error {
	expanded := Expand(n.Value, vars)
	if len(expanded.Unknown) > 0 {
		return expanded.unknownErrors()
	}
	if expanded.Value == n.Value {
		return nil
	}
	n.Value = expanded.Value

	// A plain scalar holding a variable was read as a string. Its expanded
	// value is typed as if it had been written in the document (`${PORT}`
	// may now be a number), which never makes it more than one scalar. A
	// quoted scalar stays a string.
	if n.Style == 0 && n.Tag == "!!str" {
		n.Tag = ""
	}
	return nil
}
