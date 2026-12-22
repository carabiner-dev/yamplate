# github.com/carabiner-dev/yamplate

A drop in replacement of `gopkg.in/yaml` with support for templated variables
when unmarshaling and decoding. 

## What is this?

This module emulates the stock 	gopkg.in/yaml.vX yaml packages to decode
YAML data but adds support for variable substitution on the fly. The module wraps
the native yaml modules and has minimal dependencies.

## Templating

Yaml files can embed bash-like variables in curly braces, for example `${VAR1}`
that will be replaced as the file is read from predefined values in a substitution
table. Here is an example of a templated YAML file:

```yaml
---
name: ${USER}
hostname: ${HOSTNAME} 
```

Here's an example parsing the templated example above, defining the required
variables. As you can see, the only difference from stock the yaml modules is
defininf the substitution table in the options:

```golang
package main

import yaml "github.com/carabiner-dev/yamplate"

func main() {
    // Templated YAML:
    reader := strings.NewReader(`---
name: ${USER}
hostname: ${HOSTNAME}
    `)

    // Create a decoder as usual
    dec := yaml.NewDecoder(reader)
    
    // Set the variable substitutions:
    dec.Options.Variables = map[string]string{
        "USER": "John Doe",
        "HOSTNAME": "localhost"
	}

    parsed := struct {
        Name string
        Hostname string
    }{}

    err := dec.Decode(&parsed)
}
```

If a variable is found in the template and no substitution is found in the 
symbols table, both `decoder.Decode` and `Unmarshal()` will return an error.

To write a literal `${VAR}` escape it with a second dollar sign: `$${VAR}` is
not a variable and is read as `${VAR}`.

The decoders read their source a line at a time and refuse a line longer than
`Options.MaxLineLength` (1 MiB when not set, no limit when negative) with
`ErrLineTooLong`, instead of reading a source that never ends its line into
memory.

## Values are template text

The decoders and `Unmarshal()` write the values into the YAML text before it is
parsed, so a value is read as YAML, not as data: `[a, b]` becomes a list, a
`#` starts a comment and, inside a flow mapping (`{name: ${USER}}`), a comma
starts another key. Only use values from a source you trust as much as the
template itself.

Values with a line break are refused, as they could add keys to the document:
reading a variable with such a value is an error. To allow them set
`Options.AllowLineBreaks` in a decoder or pass `WithLineBreaks(true)` to
`Unmarshal()`.

## Substituting values only

With yaml.v3, the `ValuesOnly` option turns this around: the YAML is parsed
first and variables are expanded in its scalar values only. A value is then
data: whatever it holds, it cannot change the structure of the document. Use it
whenever a value may come from a source you do not control.

```golang
dec := yaml.NewDecoderV3(reader)
dec.Options.Variables = vars
dec.Options.ValuesOnly = true

// or: yaml.Unmarshal(data, &out, yaml.WithUnmarshalerVersion("3"),
//         yaml.WithValuesOnly(true), yaml.WithVariables(vars))
```

In this mode:

- Mapping keys and comments are never expanded, and a comment may name a
  variable that is not defined.
- The template has to be valid YAML before substitution. In a flow collection
  quote the references, their braces are otherwise read as a flow mapping:
  `{name: "${USER}"}`, `["${ORG}"]`.
- An unquoted value made of variables is typed from what it expands to, as if
  it had been written in the document: `port: ${PORT}` is a number when `PORT`
  is `8080` and null when it is empty. Quote it (`"${PORT}"`) to keep a string.
- Values may contain line breaks.
- Use the decoder's `KnownFields()` method to refuse unknown keys.

You can also parse the YAML yourself and expand its strings with `Expand()`,
see below.

## Expanding strings

The substitution engine is also available on plain strings, for programs that
parse their YAML first and expand single values later, with a table that is
only known then:

```golang
res := yaml.Expand("https://github.com/${ORG}/${REPO}/releases/tag/${TAG}", map[string]string{
    "ORG": "carabiner-dev",
    "TAG": "",
})

res.Value   // https://github.com/carabiner-dev/${REPO}/releases/tag/
res.Unknown // [REPO]: referenced, but not in the table
res.Empty   // [TAG]: defined as an empty string
res.Err()   // no variable substitution defined for "REPO"
```

`Expand` never fails: it reports the unknown and empty variables and the caller
decides what they mean. `Variables()` lists the names a string references
without expanding it.
