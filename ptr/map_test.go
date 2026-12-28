package ptr_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func TestMapNil(t *testing.T) {
	var input *int
	calls := 0
	callback := func(int) string {
		calls++
		panic("unexpected invocation")
	}
	var got *string = ptr.Map(input, callback)
	if got != nil || ptr.Map[int, string](nil, callback) != nil || calls != 0 {
		t.Fatal("nil pointer must return nil without invoking the callback")
	}
	if ptr.Map[int, string](nil, nil) != nil || ptr.Map[int, string](input, nil) != nil {
		t.Fatal("nil pointer must accept a nil callback")
	}
}

func checkMapValue[T, R any](t *testing.T, input T, result R) {
	t.Helper()
	calls := 0
	var got *R = ptr.Map(ptr.To(input), func(v T) R {
		calls++
		if !reflect.DeepEqual(v, input) {
			t.Errorf("callback received %#v, want %#v", v, input)
		}
		return result
	})
	if got == nil || !reflect.DeepEqual(*got, result) || calls != 1 {
		t.Fatalf("Map returned %#v after %d calls, want pointer to %#v after one call", got, calls, result)
	}
}

func TestMapValues(t *testing.T) {
	type id int
	type label string
	type record struct{ Number int }
	checkMapValue(t, 42, "42")
	checkMapValue(t, true, 1)
	checkMapValue(t, id(7), label("seven"))
	checkMapValue(t, record{1}, []int{1})
	checkMapValue(t, []int{1, 2}, map[int]int{1: 2})
	checkMapValue(t, map[int]int{1: 2}, record{2})
	checkMapValue[any, string](t, []int{1}, "one")
	checkMapValue[int, any](t, 1, []int{1})
	checkMapValue(t, 1, 2)
	checkMapValue(t, 0, "")
	checkMapValue(t, 0, "zero")
	checkMapValue(t, 1, false)
	checkMapValue[*int, []int](t, nil, nil)
	checkMapValue[[]int, int](t, nil, 1)
	checkMapValue[map[int]int, *int](t, nil, nil)
	checkMapValue[int, []int](t, 1, nil)
	checkMapValue[any, any](t, nil, nil)
	checkMapValue[any, any](t, (*int)(nil), (*string)(nil))
	checkMapValue(t, 1, struct{}{})
	checkMapValue(t, "", [0]int{})
	if got := ptr.Map[int, string](ptr.To(42), strconv.Itoa); got == nil || *got != "42" {
		t.Fatal("explicit type arguments did not transform the value")
	}
	if got := ptr.Map(ptr.To(1), func(v int) int { return v + 1 }); got == nil || *got != 2 {
		t.Fatal("inferred same-type transformation failed")
	}
}

func TestMapAssignment(t *testing.T) {
	type input struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	type result struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	a := input{1, [1]int{2}, ptr.To(3), []int{4}, map[int]int{5: 6}}
	b := result{7, [1]int{8}, ptr.To(9), []int{10}, map[int]int{11: 12}}
	mapped := ptr.Map(&a, func(v input) result {
		if !reflect.DeepEqual(v, a) || v.Pointer != a.Pointer {
			t.Fatal("incorrect callback input")
		}
		v.Number, v.Array[0] = 100, 200
		*v.Pointer = 30
		v.Slice[0] = 40
		v.Map[5] = 60
		v.Pointer, v.Slice, v.Map = nil, nil, nil
		return b
	})
	if a.Number != 1 || a.Array[0] != 2 || *a.Pointer != 30 || a.Slice[0] != 40 || a.Map[5] != 60 {
		t.Fatalf("incorrect input assignment: %+v", a)
	}
	if mapped == &b || mapped.Pointer != b.Pointer || !reflect.DeepEqual(*mapped, b) {
		t.Fatal("incorrect mapped result")
	}
	mapped.Number, mapped.Array[0] = 70, 80
	*mapped.Pointer = 90
	mapped.Slice[0] = 100
	mapped.Map[11] = 120
	mapped.Pointer, mapped.Slice, mapped.Map = nil, nil, nil
	if b.Number != 7 || b.Array[0] != 8 || *b.Pointer != 90 || b.Slice[0] != 100 || b.Map[11] != 120 {
		t.Fatalf("incorrect result assignment: %+v", b)
	}
}

func TestMapStorage(t *testing.T) {
	original := 1
	result := "one"
	callback := func(int) string { return result }
	first := ptr.Map(&original, callback)
	second := ptr.Map(&original, callback)
	if first == &result || second == &result || first == second {
		t.Fatal("Map reused non-zero-sized storage")
	}
	*first = "first"
	result = "changed"
	if *first != "first" || *second != "one" || result != "changed" {
		t.Fatal("mapped values are not independent")
	}
	zero := func(int) struct{} { return struct{}{} }
	a, b := ptr.Map(&original, zero), ptr.Map(&original, zero)
	if a == nil || b == nil || *a != *b {
		t.Fatal("incorrect zero-sized results")
	}
	// The pointers themselves may compare equal under Go's rules.
}

func TestMapPanics(t *testing.T) {
	t.Run("nil callback", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("nil callback did not panic")
			}
		}()
		ptr.Map[int, string](ptr.To(1), nil)
	})
	t.Run("callback panic", func(t *testing.T) {
		const sentinel = "map panic"
		calls := 0
		defer func() {
			if got := recover(); got != sentinel || calls != 1 {
				t.Errorf("recovered %v after %d calls, want %q after one call", got, calls, sentinel)
			}
		}()
		ptr.Map(ptr.To(0), func(int) string { calls++; panic(sentinel) })
	})
}
