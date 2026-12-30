package js

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// Value wraps a Go value with JSON, conversion, and lookup helpers.
// The zero value represents null.
type Value struct {
	val any
}

// NewValue wraps v, returning it unchanged if it is already a Value.
func NewValue(v any) Value {
	if val, ok := v.(Value); ok {
		return val
	}
	return Value{v}
}

// Parse decodes JSON into a Value. Empty input returns a null Value without an error.
func Parse(data []byte) (v Value, err error) {
	if len(data) == 0 {
		return
	}
	err = json.Unmarshal(bytes.TrimSpace(data), &v.val)
	return
}

// MustParse decodes JSON into a Value and panics on a decoding error.
func MustParse(data []byte) Value {
	return must(Parse(data))
}

// ReadValue reads all of r and parses its contents as JSON.
// If r implements io.Closer, it is closed after reading.
func ReadValue(r io.Reader) (v Value, err error) {
	defer catch(&err)
	return Parse(readAll(r))
}

// Any returns the underlying Go value without copying it.
func (v Value) Any() any {
	return v.val
}

// MarshalJSON encodes the underlying value as JSON.
func (v Value) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.val)
}

// UnmarshalJSON decodes JSON into the underlying value.
func (v *Value) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &v.val)
}

// MarshalTo converts the value through JSON into val, which must be a non-nil pointer.
func (v Value) MarshalTo(val any) error {
	return json.Unmarshal(v.Bytes(), val)
}

// Bytes returns the JSON encoding of the value, or nil if encoding fails.
func (v Value) Bytes() (data []byte) {
	data, _ = json.Marshal(v.val)
	return
}

// JSON returns the JSON encoding of the value, or an empty string if encoding fails.
func (v Value) JSON() string {
	return string(v.Bytes())
}

// Empty reports whether the value matches a supported empty representation.
// It recognizes nil, a nil *any, false, an empty string, int(0), and empty
// map[string]any, []any, or []byte values. Other numeric zero types and
// the named Object and Array types are not currently treated as empty.
func (v Value) Empty() bool {
	if isNil(v.val) {
		return true
	}
	switch v := v.val.(type) {
	case bool:
		return !v
	case string:
		return v == ""
	case int, int32, int64, uint, uint32, uint64, float32, float64:
		return v == 0
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case []byte:
		return len(v) == 0
	}
	return false
}

// Equal compares the underlying value with b using the package Equal function.
func (v Value) Equal(b any) bool {
	return Equal(v.val, b)
}

// Cmp compares the underlying value with b using the package Cmp function.
func (v Value) Cmp(b any) int {
	return Cmp(v.val, b)
}

// IsNull reports whether the underlying interface is nil.
// An interface containing a typed nil is not considered null.
func (v Value) IsNull() bool {
	return v.val == nil
}

// IsNum reports whether the underlying value has a supported built-in numeric type.
func (v Value) IsNum() bool {
	return IsNum(v.val)
}

// IsObject reports whether Object converts the value to a non-nil object.
func (v Value) IsObject() bool {
	return v.Object() != nil
}

// IsArray reports whether the underlying value is a slice or an array.
func (v Value) IsArray() bool {
	kind := reflect.ValueOf(v.val).Kind()
	return kind == reflect.Slice || kind == reflect.Array
}

// Array converts a slice or array to an Array, returning nil if conversion fails.
// Array and []any values share their storage with the result; other types are converted through JSON.
func (v Value) Array() Array {
	if !v.IsArray() {
		return nil
	}
	switch val := v.val.(type) {
	case []any:
		return val
	case Array:
		return val
	}
	var arr []any
	v.MarshalTo(&arr) // ignore error
	return arr
}

// Object converts the value to an Object, returning nil if conversion fails.
// Object and map[string]any values share their storage with the result.
func (v Value) Object() Object {
	return newObject(v.val)
}

// Objects converts the value to an Array and converts each element to an Object.
func (v Value) Objects() []Object {
	return v.Array().Objects()
}

// Bool converts the underlying value to a boolean, including named types.
// Nil values, false, numeric zero, and NaN are false. Strings are false only
// when exactly equal to "", "0", or "false"; case and whitespace are preserved.
// Arrays, slices, and maps are true when nonempty. Pointers, channels, and
// functions are true when non-nil. Other values are true.
func (v Value) Bool() bool {
	value := reflect.ValueOf(NewValue(v.val).Any())
	switch value.Kind() {
	case reflect.Invalid:
		return false
	case reflect.Bool:
		return value.Bool()
	case reflect.String:
		s := value.String()
		return s != "" && s != "0" && s != "false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint() != 0
	case reflect.Float32, reflect.Float64:
		n := value.Float()
		return n != 0 && !math.IsNaN(n)
	case reflect.Complex64, reflect.Complex128:
		n := value.Complex()
		return n != 0 && !math.IsNaN(real(n)) && !math.IsNaN(imag(n))
	case reflect.Array, reflect.Slice, reflect.Map:
		return value.Len() != 0
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Func:
		return !value.IsNil()
	default:
		return true
	}
}

// String returns a textual representation of the value.
// Strings and bytes are returned as text. time.Time values use time.DateTime
// without fractional seconds or a time zone.
// Stringer, error, and Reader values use their text representations.
// Other values fall back to JSON.
// Reading an io.Reader consumes it; read errors are ignored.
func (v Value) String() string {
	if isNil(v.val) {
		return ""
	}
	switch val := v.val.(type) {
	case bool:
		if val {
			return "true"
		}
		return "false"
	case string:
		return val
	case []byte:
		return string(val)
	case int:
		return strconv.FormatInt(int64(val), 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case int64:
		return strconv.FormatInt(int64(val), 10)
	case uint64:
		return strconv.FormatUint(uint64(val), 10)
	case float64:
		return strconv.FormatFloat(float64(val), 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(val), 'f', -1, 64)
	case time.Time:
		return val.Format(time.DateTime)
	case fmt.Stringer:
		return val.String()
	case error:
		return val.Error()
	case io.Reader:
		data, _ := io.ReadAll(val)
		return string(data)
	}
	return v.JSON()
}

// Int converts the result of Int64 to an int.
func (v Value) Int() int {
	return int(v.Int64())
}

// Uint64 converts the result of Int64 to a uint64, including wrapping negative values.
func (v Value) Uint64() uint64 {
	return uint64(v.Int64())
}

// Int64 converts the value to an int64, truncating floating-point values.
// Booleans become 1 or 0. Strings containing a dot are parsed as floating point;
// other strings use integer parsing with base detection. Parsing errors are ignored.
func (v Value) Int64() (num int64) {
	if isNil(v.val) {
		return
	}
	switch val := v.val.(type) {
	case int:
		return int64(val)
	case uint:
		return int64(val)
	case int64:
		return int64(val)
	case uint64:
		return int64(val)
	case int32:
		return int64(val)
	case uint32:
		return int64(val)
	case float32:
		return int64(val)
	case float64:
		return int64(val)
	case bool:
		if val {
			return 1
		}
	case []byte:
		return NewValue(string(val)).Int64()
	case string:
		if strings.IndexByte(val, '.') >= 0 {
			f, _ := strconv.ParseFloat(val, 64)
			return int64(f)
		}
		num, _ = strconv.ParseInt(val, 0, 64)
	default:
		return NewValue(v.String()).Int64()
	}
	return
}

// Num is an alias for Float64.
func (v Value) Num() float64 {
	return v.Float64()
}

// Float64 converts numeric values directly and parses textual representations
// of other values. Parsing errors are ignored.
func (v Value) Float64() (num float64) {
	if isNil(v.val) {
		return
	}
	switch val := v.val.(type) {
	case nil:
		return 0
	case int:
		return float64(val)
	case uint:
		return float64(val)
	case int32:
		return float64(val)
	case uint32:
		return float64(val)
	case int64:
		return float64(val)
	case uint64:
		return float64(val)
	case float32:
		return float64(val)
	case float64:
		return float64(val)
	case []byte:
		num, _ = strconv.ParseFloat(string(val), 64)
	case string:
		num, _ = strconv.ParseFloat(val, 64)
	default:
		num, _ = strconv.ParseFloat(v.String(), 64)
	}
	return
}

// Time converts the value to a time using the supported ParseTime formats.
// It returns the zero time if parsing fails.
func (v Value) Time() time.Time {
	if t, ok := v.val.(time.Time); ok {
		return t
	}
	if IsNum(v) {
		return time.Unix(NewValue(v).Int64(), 0)
	}
	t, _ := ParseTime(ToStr(v))
	return t
}

// GetPath retrieves a value along a dot-separated path of object keys and array indices.
func (v Value) GetPath(path string) Value {
	if strings.ContainsRune(path, '.') {
		for s := range strings.SplitSeq(path, ".") {
			v = v.Get(s)
		}
		return v
	}
	return v.Get(path)
}

// Get retrieves a literal object key or an integer array index.
// Invalid array indices return a null Value; negative indices count from the end.
func (v Value) Get(key any) Value {
	if v.IsArray() {
		index, err := strconv.Atoi(ToStr(key))
		if err != nil {
			return Value{}
		}
		return v.Array().Eq(index)
	}
	if obj := v.Object(); obj != nil {
		return obj.Get(ToStr(key))
	}
	return Value{}
}

func isNil(v any) bool {
	return v == nil || v == (*any)(nil)
}

// IsNum reports whether v has a built-in integer or floating-point type.
// It does not unwrap Value or recognize user-defined numeric types.
func IsNum(v any) bool {
	switch v.(type) {
	case int, uint, int8, uint8, int16, uint16, int32, uint32, int64, uint64, float32, float64:
		return true
	}
	return false
}

// IsInt reports whether v has a built-in integer type other than uintptr.
// It does not unwrap Value or recognize user-defined integer types.
func IsInt(v any) bool {
	switch v.(type) {
	case int, uint, int8, uint8, int16, uint16, int32, uint32, int64, uint64:
		return true
	}
	return false
}

// ToBool converts v using Value.Bool.
func ToBool(v any) bool {
	return NewValue(v).Bool()
}

// ToStr converts v using Value.String.
func ToStr(v any) string {
	return NewValue(v).String()
}

// ToNum converts v using Value.Float64.
func ToNum(v any) float64 {
	return NewValue(v).Float64()
}

// ToInt converts v using Value.Int.
func ToInt(v any) int {
	return NewValue(v).Int()
}

// ToInt64 converts v using Value.Int64.
func ToInt64(v any) int64 {
	return NewValue(v).Int64()
}

// ToUint64 converts v using Value.Uint64.
func ToUint64(v any) uint64 {
	return NewValue(v).Uint64()
}

// ToTime converts v using Value.Time.
func ToTime(v any) time.Time {
	return NewValue(v).Time()
}

// IsEmpty reports whether v is empty according to Value.Empty.
func IsEmpty(v any) bool {
	return NewValue(v).Empty()
}

// Or returns the first value for which IsEmpty is false, or nil if there is none.
func Or(v ...any) any {
	for _, v := range v {
		if !IsEmpty(v) {
			return v
		}
	}
	return nil
}

// And reports whether IsEmpty is false for every value. It returns true with no arguments.
func And(v ...any) bool {
	return !slices.ContainsFunc(v, IsEmpty)
}

// Equal reports strict equality after unwrapping Value operands.
// Built-in and named real numeric types are compared as float64; NaN is never equal.
// Other operands must have the same Go type. Maps use reference identity; slices
// must share their backing pointer, length, and capacity. Go slices do not have
// JavaScript object identity, so distinct empty or zero-sized slices may compare equal.
// Other comparable Go values use ==; non-comparable values are not deeply compared.
func Equal(a, b any) bool {
	a, b = NewValue(a).Any(), NewValue(b).Any()
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	if !x.IsValid() || !y.IsValid() {
		return !x.IsValid() && !y.IsValid()
	}
	if an, ok := comparisonNumber(x); ok {
		bn, ok := comparisonNumber(y)
		return ok && an == bn
	}
	if x.Type() != y.Type() {
		return false
	}
	switch x.Kind() {
	case reflect.Map:
		return x.Pointer() == y.Pointer()
	case reflect.Slice:
		return x.Pointer() == y.Pointer() && x.Len() == y.Len() && x.Cap() == y.Cap()
	case reflect.Func:
		return x.IsNil() && y.IsNil()
	default:
		return x.Comparable() && y.Comparable() && a == b
	}
}

// Cmp compares primitive values using JavaScript-style relational coercion.
// Numbers are compared as float64, with NaN treated as zero. Strings are
// compared by UTF-16 code units; mixed primitive types are compared numerically.
// If either value is non-primitive, both are encoded as JSON and their encodings
// are compared lexicographically. Cmp panics if either JSON encoding fails.
// Cmp returning zero does not imply Equal. Mixed-type comparisons do not define
// a total order and should not be used to sort heterogeneous collections.
func Cmp(a, b any) int {
	a, b = NewValue(a).Any(), NewValue(b).Any()
	pa, aPrimitive := comparisonPrimitive(a)
	pb, bPrimitive := comparisonPrimitive(b)
	if !aPrimitive || !bPrimitive {
		return bytes.Compare(must(json.Marshal(a)), must(json.Marshal(b)))
	}
	as, aString := pa.(string)
	bs, bString := pb.(string)
	if aString && bString {
		return slices.Compare(utf16.Encode([]rune(as)), utf16.Encode([]rune(bs)))
	}
	return _cmp(comparisonFloat(pa), comparisonFloat(pb))
}

func comparisonNumber(v reflect.Value) (float64, bool) {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(v.Uint()), true
	case reflect.Float32, reflect.Float64:
		return v.Float(), true
	default:
		return 0, false
	}
}

func comparisonPrimitive(v any) (any, bool) {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return nil, true
	}
	if n, ok := comparisonNumber(rv); ok {
		return n, true
	}
	switch rv.Kind() {
	case reflect.String:
		return rv.String(), true
	case reflect.Bool:
		return rv.Bool(), true
	default:
		return nil, false
	}
}

var comparisonDecimal = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func comparisonFloat(v any) float64 {
	var n float64
	switch v := v.(type) {
	case float64:
		n = v
	case bool:
		if v {
			n = 1
		}
	case string:
		s := strings.Trim(v, "\u0009\u000a\u000b\u000c\u000d\u0020\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
		switch {
		case s == "Infinity" || s == "+Infinity":
			n = math.Inf(1)
		case s == "-Infinity":
			n = math.Inf(-1)
		case comparisonDecimal.MatchString(s):
			n, _ = strconv.ParseFloat(s, 64)
		case len(s) > 2 && s[0] == '0':
			base := 0
			switch s[1] {
			case 'x', 'X':
				base = 16
			case 'o', 'O':
				base = 8
			case 'b', 'B':
				base = 2
			}
			if base != 0 && s[2] != '+' && s[2] != '-' {
				if integer, ok := new(big.Int).SetString(s[2:], base); ok {
					n, _ = new(big.Float).SetInt(integer).Float64()
				}
			}
		}
	}
	if math.IsNaN(n) {
		return 0
	}
	return n
}

func _cmp[T int64 | float64 | string](a, b T) int {
	if a < b {
		return -1
	} else if a > b {
		return +1
	}
	return 0
}

// ParseTime accepts time.Time.String output, RFC3339Nano, RFC1123Z, common
// numeric date layouts, 10-digit Unix seconds, and 13-digit Unix milliseconds.
// It ignores surrounding whitespace and the optional monotonic clock reading.
// Empty input returns the zero time without an error.
func ParseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) >= len(time.DateTime+" -0700 Z") && s[10] == ' ' {
		if parts := goTimeString.FindStringSubmatch(s); parts != nil {
			return parseGoTime(parts[1], parts[2])
		}
	}
	if len(s) > 10 && s[10] == 'T' {
		if strings.ContainsAny(s[11:], "Z+-") {
			return time.Parse(time.RFC3339Nano, s)
		}
		// Accept T as a separator in timestamps without a time zone.
		s = s[:10] + " " + s[11:]
	}

	switch len(s) {
	case 0:
		return time.Time{}, nil
	case 6:
		return time.Parse("020106", s)
	case 8:
		return time.Parse("02.01.06", s)
	case 10:
		switch {
		case strings.IndexByte(s, '.') > 0:
			return time.Parse("02.01.2006", s)
		case strings.IndexByte(s, '-') > 0:
			return time.Parse("2006-01-02", s)
		case strings.IndexByte(s, '/') > 0:
			return time.Parse("2006/01/02", s)
		default: // unix timestamp
			ts, err := strconv.ParseInt(s, 10, 64)
			return time.Unix(ts, 0), err
		}

	case 13:
		ts, err := strconv.ParseInt(s, 10, 64)
		return time.Unix(ts/1e3, (ts%1e3)*1e6), err

	case 16:
		switch {
		case strings.IndexByte(s, '-') > 0:
			return time.Parse("2006-01-02 15:04", s)
		case strings.IndexByte(s, '/') > 0:
			return time.Parse("2006/01/02 15:04", s)
		case strings.IndexByte(s, '.') > 0:
			return time.Parse("02.01.2006 15:04", s)
		}

	case len(time.DateTime):
		switch {
		case strings.IndexByte(s, '-') > 0:
			return time.Parse(time.DateTime, s)
		case strings.IndexByte(s, '/') > 0:
			return time.Parse("2006/01/02 15:04:05", s)
		case strings.IndexByte(s, '.') > 0:
			return time.Parse("02.01.2006 15:04:05", s)
		}

	case 29:
		switch {
		case strings.IndexByte(s, '-') > 0:
			return time.Parse("2006-01-02 15:04:05.999999999", s)
		case strings.IndexByte(s, '/') > 0:
			return time.Parse("2006/01/02 15:04:05.999999999", s)
		case strings.IndexByte(s, '.') > 0:
			return time.Parse("02.01.2006 15:04:05.999999999", s)
		}

	case len(time.RFC1123Z):
		return time.Parse(time.RFC1123Z, s)
	}
	return time.Time{}, fmt.Errorf("unknown time-format: `%s`", s)
}

var goTimeString = regexp.MustCompile(`^(.+ [+-]\d{4}) (\S+)(?: m=[+-]\d+\.\d{9})?$`)

func parseGoTime(timestamp, zone string) (time.Time, error) {
	// Use the numeric offset even when the zone name is unknown to time.Parse.
	t, err := time.Parse(time.DateTime+" -0700", timestamp)
	if err != nil {
		return time.Time{}, err
	}
	name, offset := t.Zone()
	if zone == "UTC" && offset == 0 {
		return t.UTC(), nil
	}
	if zone != name {
		t = t.In(time.FixedZone(zone, offset))
	}
	return t, nil
}
