// Package iofmt handles loading, validating and rendering flotation case files.
//
// A case file is a small JSON document describing one or more flotation tanks
// and an optional feed grade. The package turns that document into a validated
// series.Chain (or a single-tank kinetics.Params) and renders a report that the
// command line can print. All parsing and validation errors are returned to the
// caller so the CLI can report them on stderr with a non-zero exit code.
package iofmt
