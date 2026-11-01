package js

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"
)

// Marshal returns the JSON encoding of v and any encoding error.
func Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

// Encode returns the JSON encoding of v as a string and panics on an encoding error.
func Encode(v any) string {
	return string(must(json.Marshal(v)))
}

// IndentEncode returns JSON formatted with two-space indentation
// and panics on an encoding error.
func IndentEncode(v any) string {
	return string(must(json.MarshalIndent(v, "", "  ")))
}

func check(err error) {
	if err != nil {
		_, file, line, _ := runtime.Caller(2)
		panic(fmt.Errorf("%w\n\t%s:%d", err, file, line))
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		_, file, line, _ := runtime.Caller(2)
		panic(fmt.Errorf("%w\n\t%s:%d", err, file, line))
	}
	return v
}

func catch(err *error) {
	if r := recover(); r != nil && err != nil && *err == nil {
		if e, ok := r.(error); ok {
			*err = e
		} else {
			*err = fmt.Errorf("%v", r)
		}
	}
}

func readAll(r io.Reader) []byte {
	if c, ok := r.(io.ReadCloser); ok && c != nil {
		defer c.Close()
	}
	return must(io.ReadAll(r))
}
