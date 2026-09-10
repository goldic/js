package js

// Set is an unordered collection of unique values using Go map key equality.
// Values must be comparable; slices, maps, and functions cause a panic.
// NaN values do not compare equal to themselves and cannot be found or deleted.
// The zero value is ready to use with Add.
type Set map[any]struct{}

// NewSet creates a set from comparable values, discarding duplicates.
func NewSet(values ...any) Set {
	set := make(Set, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}
	return set
}

// ToSet converts typed values to a Set, discarding duplicates.
// Interface values must also contain comparable dynamic values.
func ToSet[T comparable](values ...T) Set {
	set := make(Set, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}
	return set
}

// Add inserts comparable values and returns the receiver for chaining.
func (s *Set) Add(values ...any) *Set {
	if *s == nil {
		*s = make(Set, len(values))
	}
	for _, v := range values {
		(*s)[v] = struct{}{}
	}
	return s
}

// Has reports whether the set contains v.
func (s Set) Has(v any) bool {
	_, ok := s[v]
	return ok
}

// Delete removes value and reports whether it was present.
func (s Set) Delete(value any) bool {
	_, ok := s[value]
	delete(s, value)
	return ok
}

// Clear removes all values.
func (s Set) Clear() {
	clear(s)
}

// Len returns the number of values.
func (s Set) Len() int {
	return len(s)
}

// IsEmpty reports whether the set has no values.
func (s Set) IsEmpty() bool {
	return s.Len() == 0
}

// Array returns the values in an unspecified order.
func (s Set) Array() Array {
	arr := make(Array, 0, s.Len())
	for k := range s {
		arr = append(arr, k)
	}
	return arr
}
