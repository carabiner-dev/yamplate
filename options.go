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

	// ValuesOnly parses the YAML before substituting, expanding variables
	// in its scalar values only: not in keys, not in comments. A value is
	// then data, whatever it holds it cannot change the structure of the
	// document. It needs yaml.v3.
	ValuesOnly bool

	// MaxLineLength is the longest line, in bytes, a decoder reads from
	// its source, which it otherwise would read into memory until its
	// next line feed. Reading a longer line fails with ErrLineTooLong.
	// Zero is DefaultMaxLineLength, a negative value no limit. It does
	// not apply to Unmarshal, whose data is in memory already.
	MaxLineLength int
}

// DefaultMaxLineLength is the longest line a decoder reads when its options
// do not set MaxLineLength: 1 MiB.
const DefaultMaxLineLength = 1 << 20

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

// WithValuesOnly parses the YAML before substituting, expanding variables in
// its scalar values only, where a value is data and cannot change the
// structure of the document. It needs yaml.v3 (see WithUnmarshalerVersion).
func WithValuesOnly(yesno bool) DecoderOption {
	return func(opts *Options) {
		opts.ValuesOnly = yesno
	}
}
