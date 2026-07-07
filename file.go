package js

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

func ParseFile(filename string) (v Value, err error) {
	err = UnmarshalFile(filename, &v.val)
	return
}

func UnmarshalFile(filename string, v any) (err error) {
	defer catch(&err)
	f := must(os.Open(filename))
	defer f.Close()
	check(json.NewDecoder(f).Decode(v))
	return
}

func MarshalToFile(filename string, v any) error {
	return marshalToFile(filename, v, false)
}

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

func Write(w io.Writer, v any) (err error) {
	defer catch(&err)
	if rw, ok := w.(http.ResponseWriter); ok {
		rw.Header().Set("Content-Type", "application/json")
	}
	check(json.NewEncoder(w).Encode(v))
	return
}
