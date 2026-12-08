# xzwriter: a trivial Go library for compressing with XZ.

[![Apache License v2.0](https://img.shields.io/badge/license-Apache%20License%202.0-blue.svg)](https://www.apache.org/licenses/LICENSE-2.0.txt)
[![GoDoc](https://pkg.go.dev/badge/tangled.org/joh.dev/xzwriter.svg)](https://pkg.go.dev/tangled.org/joh.dev/xzwriter)

Package xzwriter provides a writer XZWriter that pipes through an external XZ
compressor.

Expects the Tukaani XZ tool in $PATH. See the XZ Utils home page:
<http://tukaani.org/xz/>

## Resource usage

After closing the writer `Usage` evaluates the child's rusage into
`MaxRSSBytes`, `UserTime` and `SystemTime`: the peak resident set size in bytes
and the CPU time charged to `xz`. `Usage` reports `ok=false` before `Close` and
on platforms without rusage.

## License
Licensed under the Apache License, Version 2.0.

## See also
https://github.com/ulikunitz/xz
