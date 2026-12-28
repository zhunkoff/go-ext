// Package reflectx provides helpers for inspecting Go values using reflection.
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
