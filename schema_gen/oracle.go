//go:build !nooracle

package main

// Oracle support needs cgo and, at runtime, an Oracle client library. Build with -tags nooracle to leave it out.
import _ "github.com/godror/godror"

const oracleSupported = true
