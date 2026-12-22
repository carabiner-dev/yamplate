// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"bytes"
	"errors"
	"fmt"

	yaml2 "gopkg.in/yaml.v2"
	yaml3 "gopkg.in/yaml.v3"
)

// Unmarshal emulates the yaml Unmarshal method but adding support for
// template substitutions.
func Unmarshal(in []byte, out interface{}, optsFncs ...DecoderOption) error {
	opts := Options{}
	for _, f := range optsFncs {
		f(&opts)
	}

	if opts.ValuesOnly {
		if opts.UnmarshalerVersion != "3" {
			return errValuesOnlyVersion
		}
		doc := yaml3.Node{}
		if err := yaml3.Unmarshal(in, &doc); err != nil {
			return err
		}
		return decodeValues(&doc, out, &opts, false)
	}

	replaced, err := expand(bytes.NewReader(in), &opts)
	if err != nil {
		return err
	}

	switch opts.UnmarshalerVersion {
	case "", "2":
		return yaml2.Unmarshal(replaced, out)
	case "3":
		return yaml3.Unmarshal(replaced, out)
	default:
		return fmt.Errorf("invalid yaml parser version (need to be 2 or 3)")
	}
}

// Decode reads the yaml data from the configured reader and decodes the YAML
// data using a real yaml decoder to z
func (d *DecoderV2) Decode(z any) error {
	if d.Options.ValuesOnly {
		return errValuesOnlyVersion
	}
	return replaceAndDecode(z, d.Decoder, d.reader)
}

// Decode reads the yaml data from the configured reader and decodes the YAML
// data using a real yaml decoder to z
func (d *DecoderV3) Decode(z any) error {
	if d.Options.ValuesOnly {
		doc := yaml3.Node{}
		if err := d.Decoder.Decode(&doc); err != nil {
			return err
		}
		return decodeValues(&doc, z, &d.Options, d.knownFields)
	}
	return replaceAndDecode(z, d.Decoder, d.reader)
}

// replaceAndDecode decodes the next YAML document from the expanding reader,
// reporting the unknown variables the reader found on the way.
//
// The yaml decoders read ahead of the document they decode, so in a stream of
// several documents an unknown variable may be reported one document early.
func replaceAndDecode(z any, yd yamlDecoder, r *expandingReader) error {
	err := yd.Decode(z)
	return errors.Join(append(r.takeErrors(), err)...)
}

// dedupeErrors returns a deduplicated list of errors based on their message.
func dedupeErrors(errs []error) []error {
	seen := map[string]bool{}
	result := []error{}
	for _, err := range errs {
		if err == nil {
			continue
		}
		msg := err.Error()
		if !seen[msg] {
			seen[msg] = true
			result = append(result, err)
		}
	}
	return result
}
