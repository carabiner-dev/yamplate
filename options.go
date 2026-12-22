// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

// defaultOptions returns the options a new decoder starts with. Each call
// returns a substitution table of its own: a table shared by all decoders
// would hand the variables written into one of them to every other.
func defaultOptions() Options {
	return Options{
		Variables:          map[string]string{},
		UnmarshalerVersion: "2",
	}
}

// Options control the behavior of the yaml templater
type Options struct {
	// Variables holds the substitution table
	Variables map[string]string

	// UnmarshalerVersion determines is the unmarshal function
	// uses gopkg.in/yaml.v2 or gopkg.in/yaml.v3. Note that this
	// does not affect the Decoder object as those embed the
	// real yaml decoder each has its own type.
	UnmarshalerVersion string

	// AllowLineBreaks lets the value of a variable span lines. Values are
	// written into the YAML text before it is parsed, so a value with a
	// line break can add keys to the document: by default, reading a
	// variable with such a value is an error.
	AllowLineBreaks bool
}

type DecoderOption func(*Options)

// WithVariables holds the substitution table with the variable name in
// the map key.
func WithVariables(vars map[string]string) DecoderOption {
	return func(opts *Options) {
		opts.Variables = vars
	}
}

// WithUnmarshalVersion determines if the unmarshal function uses
// gopkg.in/yaml.v2 or gopkg.in/yaml.v3 to un marshal the resulting
// yaml data.
func WithUnmarshalerVersion(version string) DecoderOption {
	return func(opts *Options) {
		opts.UnmarshalerVersion = version
	}
}

// WithLineBreaks allows the values of variables to contain line breaks.
// Values are written into the YAML text before it is parsed: allow line
// breaks only when every value comes from a source as trusted as the
// template itself.
func WithLineBreaks(allow bool) DecoderOption {
	return func(opts *Options) {
		opts.AllowLineBreaks = allow
	}
}
