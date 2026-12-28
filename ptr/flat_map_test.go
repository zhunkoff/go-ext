package ptr_test

import (
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func TestFlatMapNil(t *testing.T) {
	var input *int
	calls := 0
	callback := func(int) *string {
		calls++
		panic("unexpected invocation")
	}
	var got *string = ptr.FlatMap(input, callback)
	if got != nil || ptr.FlatMap[int, string](nil, callback) != nil || calls != 0 {
		t.Fatal("nil pointer must return nil without invoking the callback")
	}
	if ptr.FlatMap[int, string](nil, nil) != nil || ptr.FlatMap[int, string](input, nil) != nil {
		t.Fatal("nil input must accept a nil callback")
	}
}

func checkFlatMapValue[T, R any](t *testing.T, input T, result *R) {
	t.Helper()
	calls := 0
	var got *R = ptr.FlatMap(ptr.To(input), func(v T) *R {
		calls++
		if !reflect.DeepEqual(v, input) {
			t.Errorf("callback received %#v, want %#v", v, input)
		}
		return result
	})
	if got != result || calls != 1 {
		t.Fatalf("FlatMap returned %p after %d calls, want %p after one call", got, calls, result)
	}
}

func TestFlatMapValues(t *testing.T) {
	type id int
	type label string
	type record struct{ Value int }
	checkFlatMapValue(t, 42, ptr.To("42"))
	checkFlatMapValue(t, id(1), ptr.To(label("one")))
	checkFlatMapValue(t, record{1}, ptr.To([]int{1}))
	checkFlatMapValue(t, []int{1}, ptr.To(map[int]int{1: 2}))
	checkFlatMapValue[any, int](t, []int{1}, ptr.To(1))
	checkFlatMapValue[int, any](t, 1, ptr.To[any]([]int{1}))
	checkFlatMapValue(t, 1, ptr.To(2))
	checkFlatMapValue(t, 0, ptr.To(""))
	checkFlatMapValue[*int, int](t, nil, ptr.To(0))
	checkFlatMapValue[[]int, string](t, nil, ptr.To(""))
	checkFlatMapValue[any, any](t, nil, ptr.To[any](nil))
	checkFlatMapValue[int, []int](t, 1, ptr.To[[]int](nil))
	checkFlatMapValue[int, *int](t, 1, ptr.To[*int](nil))
	checkFlatMapValue[int, any](t, 1, ptr.To[any]((*int)(nil)))
	checkFlatMapValue[int, string](t, 1, nil)
	got := ptr.FlatMap[int, string](ptr.To(42), func(v int) *string {
		if v != 42 {
			t.Fatal("incorrect input")
		}
		return ptr.To("42")
	})
	if got == nil || *got != "42" {
		t.Fatal("type-explicit cross-type transformation failed")
	}
}

func TestFlatMapPointerIdentity(t *testing.T) {
	value := 1
	got := ptr.FlatMap(ptr.To("value"), func(string) *int { return &value })
	if got != &value {
		t.Fatal("callback pointer identity was lost")
	}
	*got = 2
	if value != 2 {
		t.Fatal("modifying the returned pointer did not affect the callback result")
	}
	value = 3
	if *got != 3 {
		t.Fatal("modifying callback result did not affect returned pointer")
	}
	inner := ptr.To([]int{1})
	aliased := ptr.FlatMap(ptr.To(7), func(int) *[]int { return inner })
	if aliased != inner {
		t.Fatal("slice pointer identity was lost")
	}
	(*aliased)[0] = 2
	if (*inner)[0] != 2 {
		t.Fatal("slice contents did not remain shared")
	}
	*inner = []int{3}
	if (*aliased)[0] != 3 {
		t.Fatal("slice header replacement was not propagated")
	}
}

func TestFlatMapAssignment(t *testing.T) {
	type record struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	original := record{1, [1]int{2}, ptr.To(3), []int{4}, map[int]int{5: 6}}
	result := "transformed"
	got := ptr.FlatMap(&original, func(v record) *string {
		if !reflect.DeepEqual(v, original) || v.Pointer != original.Pointer {
			t.Fatal("incorrect callback input")
		}
		v.Number, v.Array[0] = 100, 200
		*v.Pointer = 30
		v.Slice[0] = 40
		v.Map[5] = 60
		v.Pointer, v.Slice, v.Map = nil, nil, nil
		return &result
	})
	if got != &result || original.Number != 1 || original.Array[0] != 2 || *original.Pointer != 30 || original.Slice[0] != 40 || original.Map[5] != 60 {
		t.Fatalf("incorrect callback assignment semantics: %+v", original)
	}
}

func TestFlatMapComposition(t *testing.T) {
	firstCalls, secondCalls := 0, 0
	first := func(v string) *int {
		firstCalls++
		if v == "valid" {
			return ptr.To(0)
		}
		return nil
	}
	second := func(v int) *bool { secondCalls++; return ptr.To(v == 0) }
	got := ptr.FlatMap(ptr.FlatMap(ptr.To("valid"), first), second)
	if got == nil || !*got || firstCalls != 1 || secondCalls != 1 {
		t.Fatal("valid composition failed")
	}
	got = ptr.FlatMap(ptr.FlatMap(ptr.To("invalid"), first), second)
	if got != nil || firstCalls != 2 || secondCalls != 1 {
		t.Fatal("nil intermediate did not short-circuit")
	}
	got = ptr.FlatMap(ptr.FlatMap[string, int](nil, first), second)
	if got != nil || firstCalls != 2 || secondCalls != 1 {
		t.Fatal("nil input did not short-circuit")
	}
}

func TestFlatMapPanics(t *testing.T) {
	t.Run("nil callback", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("nil callback did not panic")
			}
		}()
		ptr.FlatMap[int, string](ptr.To(1), nil)
	})
	t.Run("callback panic", func(t *testing.T) {
		const sentinel = "flat map panic"
		calls := 0
		defer func() {
			if got := recover(); got != sentinel || calls != 1 {
				t.Errorf("recovered %v after %d calls, want %q after one call", got, calls, sentinel)
			}
		}()
		ptr.FlatMap(ptr.To(1), func(int) *string { calls++; panic(sentinel) })
	})
}
