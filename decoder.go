// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"io"

	yaml2 "gopkg.in/yaml.v2"
	yaml3 "gopkg.in/yaml.v3"
)

// Decoder aliases v2 as the default decoder
type Decoder = DecoderV2

type DecoderV2 struct {
	*yaml2.Decoder
	Options Options
	reader  *expandingReader
}

type DecoderV3 struct {
	*yaml3.Decoder
	Options Options
	reader  *expandingReader

	// knownFields records the setting of the yaml decoder, to apply it
	// when decoding values only.
	knownFields bool
}

// KnownFields makes keys of the document with no field in the struct being
// decoded into an error, as in the yaml.v3 decoder.
func (d *DecoderV3) KnownFields(enable bool) {
	d.knownFields = enable
	d.Decoder.KnownFields(enable)
}

type yamlDecoder interface {
	Decode(any) error
}

// NewDecoder emulates the NewDecoder method from the YAML packages.
func NewDecoder(original io.Reader) *Decoder {
	return NewDecoderV2(original)
}

// NewDecoderV2 emulates the NewDecoder method of gopkg.in/yaml.v2.
func NewDecoderV2(original io.Reader) *DecoderV2 {
	d := &DecoderV2{Options: defaultOptions()}
	d.reader = newExpandingReader(original, &d.Options)
	d.Decoder = yaml2.NewDecoder(d.reader)
	return d
}

// NewDecoderV3 emulates the NewDecoder method of gopkg.in/yaml.v3.
func NewDecoderV3(original io.Reader) *DecoderV3 {
	d := &DecoderV3{Options: defaultOptions()}
	d.reader = newExpandingReader(original, &d.Options)
	d.Decoder = yaml3.NewDecoder(d.reader)
	return d
}
