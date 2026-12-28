package ptr_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func assertFromOrValue[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FromOr returned %#v (%T), want %#v (%T)", got, got, want, want)
	}
}

func assertFromOrValues[T any](t *testing.T, value T) {
	t.Helper()
	var pointer *T
	var zero T

	assertFromOrValue(t, ptr.FromOr[T](nil, zero), zero)
	assertFromOrValue(t, ptr.FromOr[T](nil, value), value)
	assertFromOrValue(t, ptr.FromOr(pointer, zero), ptr.From(pointer))
	assertFromOrValue(t, ptr.FromOr(pointer, value), value)
	assertFromOrValue(t, ptr.FromOr(nil, value), value)

	assertFromOrValue(t, ptr.FromOr(&zero, value), zero)
	assertFromOrValue(t, ptr.FromOr(&value, zero), value)
	assertFromOrValue(t, ptr.FromOr(&value, zero), ptr.From(&value))
}

func TestFromOrValues(t *testing.T) {
	type id int
	type record struct {
		ID   id
		Name string
	}
	type namedSlice []int

	assertFromOrValues(t, 42)
	assertFromOrValues(t, 1.25)
	assertFromOrValues(t, 1+2i)
	assertFromOrValues(t, true)
	assertFromOrValues(t, "hello")
	assertFromOrValues(t, id(7))
	assertFromOrValues(t, record{1, "first"})
	assertFromOrValues(t, [2]int{1, 2})
	assertFromOrValues(t, ptr.To(42))
	assertFromOrValues(t, []int{1, 2})
	assertFromOrValues(t, namedSlice{1, 2})
	assertFromOrValues(t, map[string]int{"a": 1})
	assertFromOrValues(t, make(chan int))
	assertFromOrValues[any](t, "hello")
	assertFromOrValues[any](t, []int{1, 2})
	assertFromOrValues[error](t, errors.New("example"))

	// Inference from a typed pointer or a typed fallback preserves named types.
	assertFromOrValue[id](t, ptr.FromOr(ptr.To(id(7)), 8), 7)
	assertFromOrValue[id](t, ptr.FromOr(nil, id(8)), 8)
	assertFromOrValue[int](t, ptr.FromOr(ptr.To(10), 42), 10)
	assertFromOrValue[string](t, ptr.FromOr(ptr.To("actual"), "fallback"), "actual")

	// A non-nil pointer can hold an interface containing a typed nil.
	var typedNil any = (*int)(nil)
	assertFromOrValue[any](t, ptr.FromOr(&typedNil, "fallback"), typedNil)
	assertFromOrValue[any](t, ptr.FromOr[any](nil, typedNil), typedNil)
}

func TestFromOrOneLevel(t *testing.T) {
	value := 1
	fallback := 2
	pointer := &value
	if got := ptr.FromOr(&pointer, &fallback); got != pointer {
		t.Fatalf("FromOr returned %p, want %p", got, pointer)
	}
	if got := ptr.FromOr(nil, &fallback); got != &fallback {
		t.Fatalf("FromOr returned %p, want fallback %p", got, &fallback)
	}

	pointer = nil
	if got := ptr.FromOr(&pointer, &fallback); got != nil {
		t.Fatalf("FromOr returned %p for a pointer to a nil pointer", got)
	}
}

func TestFromOrFunctions(t *testing.T) {
	var pointer *func() int
	var zero func() int
	if ptr.FromOr[func() int](nil, zero) != nil || ptr.FromOr(pointer, zero) != nil {
		t.Fatal("FromOr did not return a nil function fallback")
	}

	value := func() int { return 1 }
	fallback := func() int { return 2 }
	if got := ptr.FromOr(pointer, fallback); got == nil || got() != 2 {
		t.Fatal("FromOr did not return the fallback function")
	}
	if got := ptr.FromOr(&zero, fallback); got != nil {
		t.Fatal("FromOr did not preserve the pointed-to nil function")
	}
	if got := ptr.FromOr(&value, fallback); got == nil || got() != 1 {
		t.Fatal("FromOr did not return the pointed-to function")
	}
	if got := ptr.FromOr(&value, zero); got == nil || got() != 1 {
		t.Fatal("FromOr did not return the pointed-to function with a nil fallback")
	}
}

func TestFromOrShallowCopy(t *testing.T) {
	type record struct {
		Number int
		Array  [2]int
		Ptr    *int
		Slice  []int
		Map    map[string]int
	}
	tests := []struct {
		name string
		read func(*record) record
	}{
		{"pointed-to value", func(value *record) record { return ptr.FromOr(value, record{}) }},
		{"fallback", func(value *record) record { return ptr.FromOr(nil, *value) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			number := 1
			value := record{2, [2]int{3, 4}, &number, []int{5}, map[string]int{"a": 6}}
			got := test.read(&value)
			assertFromOrValue(t, got, value)
			if got.Ptr != &number {
				t.Fatal("FromOr did not preserve pointer identity")
			}

			got.Number = 7
			got.Array[0] = 8
			*got.Ptr = 9
			got.Slice[0] = 10
			got.Map["a"] = 11
			if value.Number != 2 || value.Array != [2]int{3, 4} || number != 9 || value.Slice[0] != 10 || value.Map["a"] != 11 {
				t.Fatalf("changing the copy did not preserve assignment semantics: %+v", value)
			}

			value.Number = 12
			value.Array[1] = 13
			*value.Ptr = 14
			value.Slice[0] = 15
			value.Map["a"] = 16
			if got.Number != 7 || got.Array != [2]int{8, 4} || *got.Ptr != 14 || got.Slice[0] != 15 || got.Map["a"] != 16 {
				t.Fatalf("changing the original did not preserve assignment semantics: %+v", got)
			}

			got.Ptr = nil
			got.Slice = nil
			got.Map = nil
			if value.Ptr != &number || value.Slice == nil || value.Map == nil {
				t.Fatal("replacing references in the copy changed the original")
			}
		})
	}
}

func TestFromOrFallbackEvaluation(t *testing.T) {
	calls := 0
	value := 1
	fallback := func() int {
		calls++
		value = 10
		return 42
	}

	if got := ptr.FromOr[int](nil, fallback()); got != 42 || calls != 1 {
		t.Fatalf("nil pointer returned %d after %d fallback evaluations, want 42 after 1", got, calls)
	}
	value = 1
	if got := ptr.FromOr(&value, fallback()); got != 10 || calls != 2 {
		t.Fatalf("non-nil pointer returned %d after %d fallback evaluations, want 10 after 2", got, calls)
	}
}
