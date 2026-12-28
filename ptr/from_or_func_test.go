package ptr_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func assertFromOrFuncValues[T any](t *testing.T, name string, value T) {
	t.Helper()
	var zero T
	tests := []struct {
		name      string
		pointer   *T
		fallback  T
		want      T
		wantCalls int
	}{
		{"nil pointer, zero fallback", nil, zero, zero, 1},
		{"nil pointer, non-zero fallback", nil, value, value, 1},
		{"pointer to zero", &zero, value, zero, 0},
		{"pointer to non-zero", &value, zero, value, 0},
	}
	t.Run(name, func(t *testing.T) {
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				calls := 0
				fallback := func() T {
					calls++
					return test.fallback
				}
				for invocation := 1; invocation <= 2; invocation++ {
					got := ptr.FromOrFunc(test.pointer, fallback)
					if !reflect.DeepEqual(got, test.want) {
						t.Fatalf("FromOrFunc returned %#v (%T), want %#v (%T)", got, got, test.want, test.want)
					}
					if calls != invocation*test.wantCalls {
						t.Fatalf("after %d calls to FromOrFunc, callback invoked %d times, want %d", invocation, calls, invocation*test.wantCalls)
					}
					if want := ptr.FromOr(test.pointer, test.fallback); !reflect.DeepEqual(got, want) {
						t.Fatalf("FromOrFunc returned %#v, FromOr returned %#v", got, want)
					}
				}
			})
		}
	})
}

func TestFromOrFuncValues(t *testing.T) {
	type id int
	type record struct {
		ID   id
		Name string
	}
	type namedSlice []int

	assertFromOrFuncValues(t, "int", 42)
	assertFromOrFuncValues(t, "float", 1.25)
	assertFromOrFuncValues(t, "complex", 1+2i)
	assertFromOrFuncValues(t, "bool", true)
	assertFromOrFuncValues(t, "string", "hello")
	assertFromOrFuncValues(t, "named int", id(7))
	assertFromOrFuncValues(t, "struct", record{1, "first"})
	assertFromOrFuncValues(t, "array", [2]int{1, 2})
	assertFromOrFuncValues(t, "pointer", ptr.To(42))
	assertFromOrFuncValues(t, "slice", []int{1, 2})
	assertFromOrFuncValues(t, "named slice", namedSlice{1, 2})
	assertFromOrFuncValues(t, "map", map[string]int{"a": 1})
	assertFromOrFuncValues(t, "channel", make(chan int))
	assertFromOrFuncValues[any](t, "interface with string", "hello")
	assertFromOrFuncValues[any](t, "interface with slice", []int{1, 2})
	assertFromOrFuncValues[any](t, "interface with typed nil", (*int)(nil))
	assertFromOrFuncValues[error](t, "error interface", errors.New("example"))
}

func TestFromOrFuncTypeInference(t *testing.T) {
	type id int
	calls := 0
	fallback := func() id {
		calls++
		return 7
	}

	var pointer *id
	if got := ptr.FromOrFunc[id](nil, fallback); got != 7 || calls != 1 {
		t.Fatalf("explicit type argument returned %d after %d callback calls, want 7 after 1", got, calls)
	}
	if got := ptr.FromOrFunc(pointer, fallback); got != 7 || calls != 2 {
		t.Fatalf("typed nil pointer returned %d after %d callback calls, want 7 after 2", got, calls)
	}
	if got := ptr.FromOrFunc(nil, fallback); got != 7 || calls != 3 {
		t.Fatalf("inference from callback returned %d after %d callback calls, want 7 after 3", got, calls)
	}
	// A typed pointer alone can determine T, even for an untyped nil callback.
	var got id = ptr.FromOrFunc(ptr.To(id(0)), nil)
	if got != 0 {
		t.Fatalf("FromOrFunc returned %d for a pointer to zero", got)
	}
}

func TestFromOrFuncFunctions(t *testing.T) {
	var zero func() int
	value := func() int { return 1 }
	fallback := func() int { return 2 }
	tests := []struct {
		name      string
		pointer   *func() int
		fallback  func() int
		want      func() int
		wantCalls int
	}{
		{"nil pointer, nil function fallback", nil, zero, nil, 1},
		{"nil pointer, function fallback", nil, fallback, fallback, 1},
		{"pointer to nil function", &zero, fallback, nil, 0},
		{"pointer to function", &value, fallback, value, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			got := ptr.FromOrFunc(test.pointer, func() func() int {
				calls++
				return test.fallback
			})
			if calls != test.wantCalls {
				t.Fatalf("callback invoked %d times, want %d", calls, test.wantCalls)
			}
			if test.want == nil {
				if got != nil {
					t.Fatal("FromOrFunc returned a non-nil function, want nil")
				}
			} else if got == nil || got() != test.want() {
				t.Fatal("FromOrFunc returned the wrong function")
			}
		})
	}
}

func TestFromOrFuncFunctionClosure(t *testing.T) {
	tests := []struct {
		name string
		read func(func() int) func() int
	}{
		{"pointed-to function", func(value func() int) func() int { return ptr.FromOrFunc(&value, nil) }},
		{"fallback function", func(value func() int) func() int { return ptr.FromOrFunc(nil, func() func() int { return value }) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			value := func() int {
				calls++
				return calls
			}
			got := test.read(value)
			if got == nil {
				t.Fatal("FromOrFunc returned a nil function")
			}
			if calls != 0 {
				t.Fatalf("returned function invoked %d times before the caller called it, want 0", calls)
			}
			first, second := got(), got()
			if first != 1 || second != 2 || calls != 2 {
				t.Fatalf("returned function produced %d and %d after %d calls to the original closure, want 1 and 2 after 2", first, second, calls)
			}
		})
	}
}

func TestFromOrFuncNilCallback(t *testing.T) {
	if got := ptr.FromOrFunc(ptr.To(10), nil); got != 10 {
		t.Fatalf("FromOrFunc returned %d, want 10", got)
	}
	if got := ptr.FromOrFunc(ptr.To(0), nil); got != 0 {
		t.Fatalf("FromOrFunc returned %d, want 0", got)
	}
	if got := ptr.FromOrFunc(ptr.To[*int](nil), nil); got != nil {
		t.Fatalf("FromOrFunc returned %p, want nil", got)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("FromOrFunc did not panic for a nil pointer and nil callback")
		}
	}()
	ptr.FromOrFunc[int](nil, nil)
}

func TestFromOrFuncCallbackPanic(t *testing.T) {
	wantPanic := errors.New("callback panic")
	calls := 0
	fallback := func() int {
		calls++
		panic(wantPanic)
	}

	if got := ptr.FromOrFunc(ptr.To(0), fallback); got != 0 || calls != 0 {
		t.Fatalf("FromOrFunc returned %d after %d callback calls for a pointer to zero", got, calls)
	}
	if got := ptr.FromOrFunc(ptr.To(10), fallback); got != 10 || calls != 0 {
		t.Fatalf("FromOrFunc returned %d after %d callback calls, want 10 after 0", got, calls)
	}

	defer func() {
		if got := recover(); got != wantPanic {
			t.Errorf("recovered %v, want %v", got, wantPanic)
		}
		if calls != 1 {
			t.Errorf("panicking callback invoked %d times, want 1", calls)
		}
	}()
	ptr.FromOrFunc[int](nil, fallback)
}

func TestFromOrFuncOneLevel(t *testing.T) {
	value := 1
	fallbackValue := 2
	pointer := &value
	fallback := func() *int { return &fallbackValue }

	if got := ptr.FromOrFunc(&pointer, fallback); got != pointer {
		t.Fatalf("FromOrFunc returned %p, want %p", got, pointer)
	}
	if got := ptr.FromOrFunc(nil, fallback); got != &fallbackValue {
		t.Fatalf("FromOrFunc returned %p, want fallback %p", got, &fallbackValue)
	}
	pointer = nil
	if got := ptr.FromOrFunc(&pointer, fallback); got != nil {
		t.Fatalf("FromOrFunc returned %p for a pointer to a nil pointer", got)
	}
}

func TestFromOrFuncShallowCopy(t *testing.T) {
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
		{"pointed-to value", func(value *record) record { return ptr.FromOrFunc(value, nil) }},
		{"fallback", func(value *record) record { return ptr.FromOrFunc(nil, func() record { return *value }) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			number := 1
			value := record{2, [2]int{3, 4}, &number, []int{5}, map[string]int{"a": 6}}
			got := test.read(&value)
			if !reflect.DeepEqual(got, value) || got.Ptr != &number {
				t.Fatalf("FromOrFunc returned %+v, want %+v with the same references", got, value)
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

func TestFromOrFuncReferenceValues(t *testing.T) {
	tests := []struct {
		name        string
		useFallback bool
	}{
		{"pointed-to references", false},
		{"fallback references", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			slice := []int{1, 2, 3}[:2]
			mapping := map[string]int{"a": 3}
			slicePointer := &slice
			mapPointer := &mapping
			if test.useFallback {
				slicePointer = nil
				mapPointer = nil
			}

			gotSlice := ptr.FromOrFunc(slicePointer, func() []int { return slice })
			gotMap := ptr.FromOrFunc(mapPointer, func() map[string]int { return mapping })
			if len(gotSlice) != len(slice) || cap(gotSlice) != cap(slice) {
				t.Fatalf("returned slice has length %d and capacity %d, want %d and %d", len(gotSlice), cap(gotSlice), len(slice), cap(slice))
			}
			if gotMap == nil {
				t.Fatal("FromOrFunc returned a nil map")
			}

			gotSlice[0] = 4
			gotMap["a"] = 5
			if slice[0] != 4 {
				t.Error("changing the returned slice did not update the original slice")
			}
			if mapping["a"] != 5 {
				t.Error("changing the returned map did not update the original map")
			}

			slice[1] = 6
			mapping["b"] = 7
			if gotSlice[1] != 6 {
				t.Error("changing the original slice did not update the returned slice")
			}
			if gotMap["b"] != 7 {
				t.Error("changing the original map did not update the returned map")
			}
		})
	}
}

func TestFromOrFuncArgumentEvaluation(t *testing.T) {
	value := 1
	argumentCalls := 0
	callbackCalls := 0
	makeFallback := func() func() int {
		argumentCalls++
		value = 10
		return func() int {
			callbackCalls++
			return 42
		}
	}

	if got := ptr.FromOrFunc(&value, makeFallback()); got != 10 || argumentCalls != 1 || callbackCalls != 0 {
		t.Fatalf("FromOrFunc returned %d after %d argument evaluations and %d callback calls, want 10 after 1 and 0", got, argumentCalls, callbackCalls)
	}
	if got := ptr.FromOrFunc(nil, makeFallback()); got != 42 || argumentCalls != 2 || callbackCalls != 1 {
		t.Fatalf("FromOrFunc returned %d after %d argument evaluations and %d callback calls, want 42 after 2 and 1", got, argumentCalls, callbackCalls)
	}
}
