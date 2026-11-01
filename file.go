package js

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

// ParseFile decodes the first JSON value in filename into a Value.
func ParseFile(filename string) (v Value, err error) {
	err = UnmarshalFile(filename, &v.val)
	return
}

// UnmarshalFile opens filename and decodes its first JSON value into v.
// The destination must be a non-nil pointer.
func UnmarshalFile(filename string, v any) (err error) {
	defer catch(&err)
	f := must(os.Open(filename))
	defer f.Close()
	check(json.NewDecoder(f).Decode(v))
	return
}

// MarshalToFile writes v as JSON with a trailing newline to filename.
// It writes a temporary sibling file and renames it over the destination.
func MarshalToFile(filename string, v any) error {
	return marshalToFile(filename, v, false)
}

// MarshalIndentToFile writes v as JSON with one-space indentation and a
// trailing newline, using a temporary sibling file before replacing filename.
func MarshalIndentToFile(filename string, v any) error {
	return marshalToFile(filename, v, true)
}

func marshalToFile(filename string, v any, indent bool) (err error) {
	defer catch(&err)
	tmpFilename := filename + "__.tmp"
	defer os.Remove(tmpFilename)
	func() {
		f := must(os.Create(tmpFilename))
		defer f.Close()
		enc := json.NewEncoder(f)
		if indent {
			enc.SetIndent("", " ")
		}
		check(enc.Encode(v))
	}()
	check(os.Rename(tmpFilename, filename))
	return
}

// Write encodes v as JSON with a trailing newline to w.
// For an http.ResponseWriter, it sets Content-Type to application/json.
func Write(w io.Writer, v any) (err error) {
	defer catch(&err)
	if rw, ok := w.(http.ResponseWriter); ok {
		rw.Header().Set("Content-Type", "application/json")
	}
	check(json.NewEncoder(w).Encode(v))
	return
}
