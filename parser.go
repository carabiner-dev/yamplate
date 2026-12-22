// SPDX-FileCopyrightText: Copyright 2025 Carabiner Systems, Inc
// SPDX-License-Identifier: Apache-2.0

package yamlplate

import (
	"bufio"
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

	replacedin := ""
	scanner := bufio.NewScanner(bytes.NewReader(in))
	errs := []error{}
	for scanner.Scan() {
		expanded := Expand(scanner.Text(), opts.Variables)
		errs = append(errs, expanded.unknownErrors()...)
		replacedin += expanded.Value + "\n"
	}

	if err := errors.Join(dedupeErrors(errs)...); err != nil {
		return err
	}

	switch opts.UnmarshalerVersion {
	case "", "2":
		return yaml2.Unmarshal([]byte(replacedin), out)
	case "3":
		return yaml3.Unmarshal([]byte(replacedin), out)
	default:
		return fmt.Errorf("invalid yaml parser version (need to be 2 or 3)")
	}
}

// Decode reads the yaml data from the configured reader and decodes the YAML
// data using a real yaml decoder to z
func (d *DecoderV2) Decode(z any) error {
	return replaceAndDecode(z, d.Decoder, &d.pointers, &d.Options)
}

// Decode reads the yaml data from the configured reader and decodes the YAML
// data using a real yaml decoder to z
func (d *DecoderV3) Decode(z any) error {
	return replaceAndDecode(z, d.Decoder, &d.pointers, &d.Options)
}

// replaceAndDecode reads the yaml, data, replaces the variables and decodes
// the resulting yaml
func replaceAndDecode(z any, yd yamlDecoder, pts *decoderIoPointers, opts *Options) error {
	varErrs := []error{}

	go func() {
		for pts.scanner.Scan() {
			// Replace the lines as we read them
			expanded := Expand(pts.scanner.Text(), opts.Variables)
			varErrs = append(varErrs, expanded.unknownErrors()...)

			if _, err := pts.writer.Write([]byte(expanded.Value + "\n")); err != nil {
				varErrs = append(varErrs, fmt.Errorf("writing susbtituted line %w", err))
				return
			}
		}
		pts.writer.Close() //nolint:errcheck,gosec
	}()

	if err := yd.Decode(z); err != nil {
		varErrs = append(varErrs, err)
	}

	return errors.Join(dedupeErrors(varErrs)...)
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
