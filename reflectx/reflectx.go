// Package reflectx provides helpers for inspecting Go values and types using reflection.
package reflectx

import "reflect"

// IsNil reports whether value is a nil interface or contains a typed nil.
// It supports pointers, channels, functions, maps, slices, and unsafe pointers,
// including named types. It returns false for non-nil values and for values
// of types that cannot be nil, even if they are zero values.
//
// IsNil examines only the immediate dynamic value of the argument. For
// example, a non-nil pointer to a nil pointer returns false. It accepts values
// of any type without panicking or invoking methods on them.
func IsNil(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Pointer, reflect.Chan, reflect.Func, reflect.Map, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	default:
		return false
	}
}

// TypeFor returns the non-nil reflect.Type representing the type argument T,
// including interface types, without requiring a value of T.
// It has the same semantics as reflect.TypeFor, introduced in Go 1.22.
func TypeFor[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}
