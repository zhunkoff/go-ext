package ptr_test

import (
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func checkFilterNil[T any](t *testing.T) {
	t.Helper()
	var input *T
	calls := 0
	predicate := func(T) bool {
		calls++
		panic("unexpected invocation")
	}
	if ptr.Filter(input, predicate) != nil || ptr.Filter[T](nil, predicate) != nil || calls != 0 {
		t.Fatal("nil pointer must return nil without invoking the predicate")
	}
	if ptr.Filter(input, nil) != nil || ptr.Filter[T](nil, nil) != nil {
		t.Fatal("nil input must accept a nil predicate")
	}
}

func TestFilterNil(t *testing.T) {
	checkFilterNil[int](t)
	checkFilterNil[[]int](t)
	checkFilterNil[*int](t)
	checkFilterNil[any](t)
}

func checkFilterValue[T any](t *testing.T, value T) {
	t.Helper()
	p := ptr.To(value)
	for _, accept := range []bool{true, false} {
		calls := 0
		var got *T = ptr.Filter(p, func(v T) bool {
			calls++
			if !reflect.DeepEqual(v, value) {
				t.Errorf("predicate received %#v, want %#v", v, value)
			}
			return accept
		})
		var want *T
		if accept {
			want = p
		}
		if got != want || calls != 1 {
			t.Fatalf("Filter returned %p after %d calls, want %p after one call", got, calls, want)
		}
	}
}

func TestFilterValues(t *testing.T) {
	type id int
	type record struct{ Value int }
	checkFilterValue(t, 42)
	checkFilterValue(t, 0)
	checkFilterValue(t, false)
	checkFilterValue(t, "text")
	checkFilterValue(t, id(7))
	checkFilterValue(t, record{1})
	checkFilterValue(t, record{})
	checkFilterValue(t, []int{1, 2})
	checkFilterValue(t, map[int]int{1: 2})
	checkFilterValue(t, ptr.To(1))
	checkFilterValue[any](t, "value")
	checkFilterValue[any](t, []int{1})
	checkFilterValue[*int](t, nil)
	checkFilterValue[[]int](t, nil)
	checkFilterValue[map[int]int](t, nil)
	checkFilterValue[func()](t, nil)
	checkFilterValue[chan int](t, nil)
	checkFilterValue[any](t, nil)
	checkFilterValue[any](t, (*int)(nil))
	positive := func(v int) bool { return v > 0 }
	p := ptr.To(1)
	if ptr.Filter(p, positive) != p || ptr.Filter(ptr.To(-1), positive) != nil {
		t.Fatal("incorrect value-based filtering")
	}
}

func TestFilterIdentity(t *testing.T) {
	original := 1
	accepted := ptr.Filter(&original, func(int) bool { return true })
	if accepted != &original {
		t.Fatal("Filter did not return the original pointer")
	}
	*accepted = 2
	if original != 2 {
		t.Fatal("mutation through filtered pointer was lost")
	}
	original = 3
	if *accepted != 3 {
		t.Fatal("mutation through original pointer was lost")
	}
}

func TestFilterAssignment(t *testing.T) {
	type record struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	for _, accept := range []bool{true, false} {
		original := record{1, [1]int{2}, ptr.To(3), []int{4}, map[int]int{5: 6}}
		got := ptr.Filter(&original, func(v record) bool {
			if !reflect.DeepEqual(v, original) || v.Pointer != original.Pointer {
				t.Fatal("incorrect predicate input")
			}
			v.Number, v.Array[0] = 100, 200
			*v.Pointer = 30
			v.Slice[0] = 40
			v.Map[5] = 60
			v.Pointer, v.Slice, v.Map = nil, nil, nil
			return accept
		})
		if original.Number != 1 || original.Array[0] != 2 || *original.Pointer != 30 || original.Slice[0] != 40 || original.Map[5] != 60 {
			t.Fatalf("incorrect assignment semantics: %+v", original)
		}
		if (accept && got != &original) || (!accept && got != nil) {
			t.Fatal("incorrect result pointer")
		}
	}
}

func TestFilterPanics(t *testing.T) {
	t.Run("nil predicate", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("nil predicate did not panic")
			}
		}()
		ptr.Filter(ptr.To(1), nil)
	})
	t.Run("predicate panic", func(t *testing.T) {
		const sentinel = "filter panic"
		calls := 0
		defer func() {
			if got := recover(); got != sentinel || calls != 1 {
				t.Errorf("recovered %v after %d calls, want %q after one call", got, calls, sentinel)
			}
		}()
		ptr.Filter(ptr.To(1), func(int) bool { calls++; panic(sentinel) })
	})
}
