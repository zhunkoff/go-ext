package ptr_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func assertPointer[T any](t *testing.T, got *T, want T) {
	t.Helper()
	if got == nil {
		t.Fatal("To returned a nil pointer")
	}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("got %#v, want %#v", *got, want)
	}
}

func TestToValues(t *testing.T) {
	const count = 42
	assertPointer[int](t, ptr.To(count), 42)
	assertPointer[int64](t, ptr.To[int64](42), 42)
	assertPointer[uint8](t, ptr.To(uint8(255)), 255)
	assertPointer[float64](t, ptr.To(1.25), 1.25)
	assertPointer[complex128](t, ptr.To(1+2i), 1+2i)
	assertPointer[rune](t, ptr.To('a'), 'a')
	assertPointer[bool](t, ptr.To(true), true)
	assertPointer[string](t, ptr.To("hello"), "hello")

	length := 5
	assertPointer[int](t, ptr.To(length*2+1), 11)

	type id int
	assertPointer[id](t, ptr.To(id(7)), 7)
	assertPointer[id](t, ptr.To[id](8), 8)

	type record struct {
		ID   int
		Name string
	}
	assertPointer(t, ptr.To(record{1, "first"}), record{1, "first"})
	assertPointer(t, ptr.To([2]int{1, 2}), [2]int{1, 2})
	assertPointer(t, ptr.To([]int{1, 2}), []int{1, 2})
	assertPointer(t, ptr.To(map[string]int{"a": 1}), map[string]int{"a": 1})

	var value any = "hello"
	assertPointer[any](t, ptr.To(value), "hello")
	assertPointer[any](t, ptr.To[any](42), 42)
}

func TestToZeroAndNilValues(t *testing.T) {
	assertPointer[int](t, ptr.To(0), 0)
	assertPointer[bool](t, ptr.To(false), false)
	assertPointer[string](t, ptr.To(""), "")
	assertPointer(t, ptr.To(struct{ Value int }{}), struct{ Value int }{})
	assertPointer(t, ptr.To([2]int{}), [2]int{})
	assertPointer(t, ptr.To(struct{}{}), struct{}{})

	var p *int
	var slice []int
	var m map[string]int
	var value any
	var ch chan int
	var fn func()

	assertPointer[*int](t, ptr.To(p), nil)
	assertPointer[*int](t, ptr.To[*int](nil), nil)
	assertPointer[[]int](t, ptr.To(slice), nil)
	assertPointer[[]int](t, ptr.To[[]int](nil), nil)
	assertPointer[map[string]int](t, ptr.To(m), nil)
	assertPointer[map[string]int](t, ptr.To[map[string]int](nil), nil)
	assertPointer[any](t, ptr.To(value), nil)
	assertPointer[any](t, ptr.To[any](nil), nil)
	assertPointer[chan int](t, ptr.To(ch), nil)
	assertPointer[func()](t, ptr.To(fn), nil)

	var typedNil any = p
	assertPointer[any](t, ptr.To(typedNil), (*int)(nil))
}

func TestToIndependentCopies(t *testing.T) {
	value := 1
	first := ptr.To(value)
	second := ptr.To(value)
	assertPointer(t, first, 1)
	assertPointer(t, second, 1)
	if first == &value || second == &value || first == second {
		t.Fatal("To did not return distinct pointers to non-zero-sized values")
	}

	*first = 2
	if value != 1 || *second != 1 {
		t.Fatal("changing the first copy affected the original or second copy")
	}
	value = 3
	if *first != 2 || *second != 1 {
		t.Fatal("changing the original affected a copy")
	}
	*second = 4
	if value != 3 || *first != 2 {
		t.Fatal("changing the second copy affected the original or first copy")
	}
}

func TestToShallowCopy(t *testing.T) {
	type record struct {
		Number int
		Ptr    *int
		Slice  []int
		Map    map[string]int
	}
	number := 1
	value := record{1, &number, []int{2}, map[string]int{"a": 3}}
	got := ptr.To(value)
	assertPointer(t, got, value)

	value.Number = 4
	*value.Ptr = 5
	value.Slice[0] = 6
	value.Map["a"] = 7
	if got.Number != 1 || got.Ptr != &number || *got.Ptr != 5 || got.Slice[0] != 6 || got.Map["a"] != 7 {
		t.Fatalf("To did not preserve assignment semantics: %+v", got)
	}

	got.Number = 8
	*got.Ptr = 9
	got.Slice[0] = 10
	got.Map["a"] = 11
	if value.Number != 4 || number != 9 || value.Slice[0] != 10 || value.Map["a"] != 11 {
		t.Fatalf("changing the copy did not preserve assignment semantics: %+v", value)
	}

	got.Ptr = nil
	got.Slice = nil
	got.Map = nil
	if value.Ptr != &number || value.Slice == nil || value.Map == nil {
		t.Fatal("replacing references in the copy changed the original")
	}
}

func assertFromValue[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("From returned %#v (%T), want %#v (%T)", got, got, want, want)
	}
}

func assertFromNilPointer[T any](t *testing.T) {
	t.Helper()
	var pointer *T
	var zero T
	assertFromValue[T](t, ptr.From[T](nil), zero)
	assertFromValue[T](t, ptr.From(pointer), zero)
}

func TestFromNilPointers(t *testing.T) {
	type id int
	type record struct {
		ID   id
		Name string
	}
	type namedSlice []int

	assertFromNilPointer[int](t)
	assertFromNilPointer[float64](t)
	assertFromNilPointer[complex128](t)
	assertFromNilPointer[bool](t)
	assertFromNilPointer[string](t)
	assertFromNilPointer[id](t)
	assertFromNilPointer[record](t)
	assertFromNilPointer[[2]int](t)
	assertFromNilPointer[*int](t)
	assertFromNilPointer[[]int](t)
	assertFromNilPointer[namedSlice](t)
	assertFromNilPointer[map[string]int](t)
	assertFromNilPointer[chan int](t)
	assertFromNilPointer[func()](t)
	assertFromNilPointer[any](t)
	assertFromNilPointer[error](t)
}

func assertFromRoundTrip[T any](t *testing.T, value T) {
	t.Helper()
	assertFromValue[T](t, ptr.From(&value), value)
	assertFromValue[T](t, ptr.From(ptr.To(value)), value)
}

func TestFromValues(t *testing.T) {
	type id int
	type record struct {
		ID   id
		Name string
	}
	type namedSlice []int

	assertFromRoundTrip(t, 0)
	assertFromRoundTrip(t, 42)
	assertFromRoundTrip(t, false)
	assertFromRoundTrip(t, true)
	assertFromRoundTrip(t, "")
	assertFromRoundTrip(t, "hello")
	assertFromRoundTrip(t, id(7))
	assertFromRoundTrip(t, record{})
	assertFromRoundTrip(t, record{1, "first"})
	assertFromRoundTrip(t, [2]int{})
	assertFromRoundTrip(t, [2]int{1, 2})
	assertFromRoundTrip(t, struct{}{})
	assertFromRoundTrip(t, []int{1, 2})
	assertFromRoundTrip(t, namedSlice{1, 2})
	assertFromRoundTrip(t, map[string]int{"a": 1})
	assertFromRoundTrip[any](t, "hello")
	assertFromRoundTrip[error](t, errors.New("example"))
	assertFromRoundTrip[any](t, (*int)(nil))

	assertFromRoundTrip[*int](t, nil)
	assertFromRoundTrip[[]int](t, nil)
	assertFromRoundTrip[map[string]int](t, nil)
	assertFromRoundTrip[chan int](t, nil)
	assertFromRoundTrip[func()](t, nil)
	assertFromRoundTrip[any](t, nil)
	assertFromRoundTrip[error](t, nil)
}

func TestFromReferenceValues(t *testing.T) {
	value := 42
	pointer := &value
	if got := ptr.From(&pointer); got != pointer {
		t.Fatalf("From returned %p, want %p", got, pointer)
	}
	if got := ptr.From(ptr.To(pointer)); got != pointer {
		t.Fatalf("From(To(pointer)) returned %p, want %p", got, pointer)
	}

	channel := make(chan int)
	if got := ptr.From(&channel); got != channel {
		t.Fatal("From did not preserve channel identity")
	}

	calls := 0
	function := func() { calls++ }
	got := ptr.From(&function)
	if got == nil {
		t.Fatal("From returned a nil function")
	}
	got()
	if calls != 1 {
		t.Fatalf("function called %d times, want 1", calls)
	}
}

func TestFromShallowCopy(t *testing.T) {
	type record struct {
		Number int
		Array  [2]int
		Ptr    *int
		Slice  []int
		Map    map[string]int
	}
	number := 1
	value := record{2, [2]int{3, 4}, &number, []int{5}, map[string]int{"a": 6}}
	got := ptr.From(&value)
	assertFromValue(t, got, value)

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
	if got.Number != 7 || got.Array != [2]int{8, 4} || got.Ptr != &number || *got.Ptr != 14 || got.Slice[0] != 15 || got.Map["a"] != 16 {
		t.Fatalf("changing the pointed-to value did not preserve assignment semantics: %+v", got)
	}

	got.Ptr = nil
	got.Slice = nil
	got.Map = nil
	if value.Ptr != &number || value.Slice == nil || value.Map == nil {
		t.Fatal("replacing references in the copy changed the pointed-to value")
	}
}
