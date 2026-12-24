package ptr_test

import (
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
