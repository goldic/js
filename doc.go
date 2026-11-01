// Package js provides JavaScript-style helpers for working with Go values and JSON.
// Value wraps arbitrary values; Object and Array provide map and slice helpers,
// and Set stores unique comparable values using Go map equality.
//
// The package also supports JSON files and HTTP requests. Conversion and equality
// rules are defined by the individual helpers and do not exactly match JavaScript.
package js
