package ptr_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func TestEqualFuncNil(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b *int
		want bool
	}{
		{"both nil", nil, nil, true},
		{"left nil", nil, ptr.To(0), false},
		{"right nil", ptr.To(0), nil, false},
		{"left nil nonzero", nil, ptr.To(1), false},
		{"right nil nonzero", ptr.To(1), nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			panicCallback := func(int, int) bool {
				calls++
				panic("unexpected invocation")
			}
			if got := ptr.EqualFunc(tc.a, tc.b, panicCallback); got != tc.want || calls != 0 {
				t.Fatalf("got %t and %d callback calls, want %t and zero calls", got, calls, tc.want)
			}
			if got := ptr.EqualFunc(tc.a, tc.b, nil); got != tc.want {
				t.Fatalf("nil callback returned %t, want %t", got, tc.want)
			}
		})
	}
	if !ptr.EqualFunc[int](nil, nil, nil) || !ptr.EqualFunc(nil, nil, func(int, int) bool { return false }) {
		t.Fatal("explicit type argument or inference from callback failed")
	}
}

func TestEqualFuncInvocation(t *testing.T) {
	a, b := ptr.To(1), ptr.To(2)
	for _, tc := range []struct {
		name   string
		a, b   *int
		result bool
	}{
		{"true for different values", a, b, true},
		{"false for different values", b, a, false},
		{"false for identical pointer", a, a, false},
		{"true for zero values", ptr.To(0), ptr.To(0), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got := ptr.EqualFunc(tc.a, tc.b, func(left, right int) bool {
				calls++
				if left != *tc.a || right != *tc.b {
					t.Errorf("callback got %d, %d; want %d, %d", left, right, *tc.a, *tc.b)
				}
				return tc.result
			})
			if got != tc.result || calls != 1 {
				t.Fatalf("got %t and %d calls, want %t and one call", got, calls, tc.result)
			}
		})
	}
}

func TestEqualFuncTypes(t *testing.T) {
	type name string
	type record struct{ Values []int }
	if !ptr.EqualFunc(ptr.To(name("Example")), ptr.To(name("example")), func(a, b name) bool { return strings.EqualFold(string(a), string(b)) }) {
		t.Fatal("named type custom equality failed")
	}
	if !ptr.EqualFunc(ptr.To(record{[]int{1}}), ptr.To(record{[]int{1, 2}}), func(a, b record) bool { return a.Values[0] == b.Values[0] }) {
		t.Fatal("struct custom equality failed")
	}
	if !ptr.EqualFunc(ptr.To([]byte{1, 2}), ptr.To([]byte{1, 2}), bytes.Equal) || ptr.EqualFunc(ptr.To([]byte{1}), ptr.To([]byte{2}), bytes.Equal) {
		t.Fatal("slice equality failed")
	}
	if !ptr.EqualFunc(ptr.To(map[string]int{"x": 1}), ptr.To(map[string]int{"y": 1}), func(a, b map[string]int) bool { return a["x"] == b["y"] }) {
		t.Fatal("map custom equality failed")
	}
	if !ptr.EqualFunc(ptr.To(func() int { return 1 }), ptr.To(func() int { return 1 }), func(a, b func() int) bool { return a() == b() }) {
		t.Fatal("function custom equality failed")
	}
	if !ptr.EqualFunc(ptr.To(ptr.To(1)), ptr.To(ptr.To(1)), func(a, b *int) bool { return *a == *b }) {
		t.Fatal("pointer custom equality failed")
	}
	if !ptr.EqualFunc(ptr.To[any]([]int{1}), ptr.To[any](1), func(a, b any) bool { return a.([]int)[0] == b.(int) }) {
		t.Fatal("interface custom equality failed")
	}
}

func checkEqualFuncNilValues[T any](t *testing.T, value T, isNil func(T) bool) {
	t.Helper()
	calls := 0
	got := ptr.EqualFunc(ptr.To(value), ptr.To(value), func(a, b T) bool {
		calls++
		return isNil(a) && isNil(b)
	})
	if !got || calls != 1 {
		t.Fatalf("nil element values returned %t with %d calls, want true and one call", got, calls)
	}
}

func TestEqualFuncNilElements(t *testing.T) {
	checkEqualFuncNilValues(t, (*int)(nil), func(v *int) bool { return v == nil })
	checkEqualFuncNilValues(t, []byte(nil), func(v []byte) bool { return v == nil })
	checkEqualFuncNilValues(t, map[int]int(nil), func(v map[int]int) bool { return v == nil })
	checkEqualFuncNilValues(t, (func())(nil), func(v func()) bool { return v == nil })
	checkEqualFuncNilValues[any](t, nil, func(v any) bool { return v == nil })
	checkEqualFuncNilValues[any](t, (*int)(nil), func(v any) bool { return v.(*int) == nil })
}

func TestEqualFuncAssignment(t *testing.T) {
	type record struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	a := record{1, [1]int{2}, ptr.To(3), []int{4}, map[int]int{5: 6}}
	b := record{7, [1]int{8}, ptr.To(9), []int{10}, map[int]int{11: 12}}
	got := ptr.EqualFunc(&a, &b, func(left, right record) bool {
		if left.Number != 1 || right.Number != 7 {
			t.Fatal("incorrect input order")
		}
		left.Number, right.Number = 100, 200
		left.Array[0], right.Array[0] = 100, 200
		*left.Pointer, *right.Pointer = 30, 90
		left.Slice[0], right.Slice[0] = 40, 100
		left.Map[5], right.Map[11] = 60, 120
		left.Pointer, right.Pointer = nil, nil
		left.Slice, right.Slice = nil, nil
		left.Map, right.Map = nil, nil
		return true
	})
	if !got || a.Number != 1 || b.Number != 7 || a.Array[0] != 2 || b.Array[0] != 8 ||
		*a.Pointer != 30 || *b.Pointer != 90 || a.Slice[0] != 40 || b.Slice[0] != 100 || a.Map[5] != 60 || b.Map[11] != 120 {
		t.Fatalf("unexpected shallow-copy behavior: %+v, %+v", a, b)
	}
}

func TestEqualFuncPanics(t *testing.T) {
	t.Run("nil callback", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("nil callback did not panic")
			}
		}()
		ptr.EqualFunc(ptr.To(1), ptr.To(1), nil)
	})
	t.Run("callback panic", func(t *testing.T) {
		const sentinel = "comparison panic"
		calls := 0
		defer func() {
			if got := recover(); got != sentinel || calls != 1 {
				t.Errorf("recovered %v after %d calls, want %q after one call", got, calls, sentinel)
			}
		}()
		ptr.EqualFunc(ptr.To(1), ptr.To(2), func(int, int) bool { calls++; panic(sentinel) })
	})
}
