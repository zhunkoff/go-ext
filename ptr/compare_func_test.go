package ptr_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func TestCompareFuncNil(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b *int
		want int
	}{
		{"both nil", nil, nil, 0},
		{"left nil", nil, ptr.To(0), -1},
		{"right nil", ptr.To(0), nil, 1},
		{"left nil nonzero", nil, ptr.To(1), -1},
		{"right nil nonzero", ptr.To(1), nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			panicComparator := func(int, int) int { calls++; panic("unexpected invocation") }
			if got := ptr.CompareFunc(tc.a, tc.b, panicComparator); got != tc.want || calls != 0 {
				t.Fatalf("got %d after %d calls, want %d and zero calls", got, calls, tc.want)
			}
			if got := ptr.CompareFunc(tc.a, tc.b, nil); got != tc.want {
				t.Fatalf("got %d for nil callback, want %d", got, tc.want)
			}
		})
	}
	if ptr.CompareFunc[int](nil, nil, nil) != 0 || ptr.CompareFunc(nil, nil, func(int, int) int { return 7 }) != 0 {
		t.Fatal("explicit type argument or inference from comparator failed")
	}
	var nilElement *int
	if ptr.CompareFunc(nil, &nilElement, nil) != -1 || ptr.CompareFunc(&nilElement, nil, nil) != 1 {
		t.Fatal("nil pointer must precede pointer to nil element")
	}
}

func TestCompareFuncResult(t *testing.T) {
	a, b := ptr.To(1), ptr.To(2)
	for _, tc := range []struct {
		a, b   *int
		result int
	}{
		{a, b, math.MinInt},
		{a, b, -5},
		{b, a, 0},
		{b, a, 7},
		{a, b, math.MaxInt},
		{a, a, -4},
		{ptr.To(0), ptr.To(0), 2},
	} {
		calls := 0
		got := ptr.CompareFunc(tc.a, tc.b, func(left, right int) int {
			calls++
			if left != *tc.a || right != *tc.b {
				t.Errorf("comparator got %d, %d; want %d, %d", left, right, *tc.a, *tc.b)
			}
			return tc.result
		})
		if got != tc.result || calls != 1 {
			t.Fatalf("got %d after %d calls, want %d and one call", got, calls, tc.result)
		}
	}
}

func checkCompareFuncValues[T any](t *testing.T, a, b T, compare func(T, T) int, want int) {
	t.Helper()
	calls := 0
	got := ptr.CompareFunc(ptr.To(a), ptr.To(b), func(left, right T) int {
		calls++
		if !reflect.DeepEqual(left, a) || !reflect.DeepEqual(right, b) {
			t.Errorf("comparator received %#v, %#v, want %#v, %#v", left, right, a, b)
		}
		return compare(left, right)
	})
	if got != want || calls != 1 {
		t.Fatalf("got %d after %d calls, want %d and one call", got, calls, want)
	}
}

func TestCompareFuncTypes(t *testing.T) {
	type name string
	type record struct{ Values []int }
	checkCompareFuncValues(t, 3, 1, func(a, b int) int { return b - a }, -2)
	checkCompareFuncValues(t, "long", "a", func(a, b string) int { return len(a) - len(b) }, 3)
	checkCompareFuncValues(t, name("a"), name("long"), func(a, b name) int { return len(a) - len(b) }, -3)
	checkCompareFuncValues(t, record{[]int{1, 2}}, record{[]int{3}}, func(a, b record) int { return len(a.Values) - len(b.Values) }, 1)
	checkCompareFuncValues(t, []int{1, 2}, []int{}, func(a, b []int) int { return len(a) - len(b) }, 2)
	checkCompareFuncValues(t, map[int]int{1: 2}, map[int]int{1: 3}, func(a, b map[int]int) int { return a[1] - b[1] }, -1)
	checkCompareFuncValues(t, ptr.To(3), ptr.To(1), func(a, b *int) int { return *a - *b }, 2)
	checkCompareFuncValues[any](t, []int{1, 2}, 1, func(a, b any) int { return len(a.([]int)) - b.(int) }, 1)
}

func checkCompareFuncNilElements[T any](t *testing.T, value T, isNil func(T) bool) {
	t.Helper()
	calls := 0
	got := ptr.CompareFunc(ptr.To(value), ptr.To(value), func(a, b T) int {
		calls++
		if !isNil(a) || !isNil(b) {
			t.Error("nil element values not passed to comparator")
		}
		return 9
	})
	if got != 9 || calls != 1 {
		t.Fatalf("got %d after %d calls, want 9 and one call", got, calls)
	}
}

func TestCompareFuncNilElements(t *testing.T) {
	checkCompareFuncNilElements(t, (*int)(nil), func(v *int) bool { return v == nil })
	checkCompareFuncNilElements(t, []int(nil), func(v []int) bool { return v == nil })
	checkCompareFuncNilElements(t, map[int]int(nil), func(v map[int]int) bool { return v == nil })
	checkCompareFuncNilElements(t, (func())(nil), func(v func()) bool { return v == nil })
	checkCompareFuncNilElements(t, (chan int)(nil), func(v chan int) bool { return v == nil })
	checkCompareFuncNilElements[any](t, nil, func(v any) bool { return v == nil })
	checkCompareFuncNilElements[any](t, (*int)(nil), func(v any) bool { return v.(*int) == nil })
}

func TestCompareFuncAssignment(t *testing.T) {
	type record struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	a := record{1, [1]int{2}, ptr.To(3), []int{4}, map[int]int{5: 6}}
	b := record{7, [1]int{8}, ptr.To(9), []int{10}, map[int]int{11: 12}}
	got := ptr.CompareFunc(&a, &b, func(left, right record) int {
		if !reflect.DeepEqual(left, a) || !reflect.DeepEqual(right, b) || left.Pointer != a.Pointer || right.Pointer != b.Pointer {
			t.Fatal("incorrect comparator input")
		}
		left.Number, right.Number = 100, 200
		left.Array[0], right.Array[0] = 100, 200
		*left.Pointer, *right.Pointer = 30, 90
		left.Slice[0], right.Slice[0] = 40, 100
		left.Map[5], right.Map[11] = 60, 120
		left.Pointer, right.Pointer = nil, nil
		left.Slice, right.Slice = nil, nil
		left.Map, right.Map = nil, nil
		return -7
	})
	if got != -7 || a.Number != 1 || b.Number != 7 || a.Array[0] != 2 || b.Array[0] != 8 ||
		*a.Pointer != 30 || *b.Pointer != 90 || a.Slice[0] != 40 || b.Slice[0] != 100 || a.Map[5] != 60 || b.Map[11] != 120 {
		t.Fatalf("incorrect assignment semantics: %+v, %+v", a, b)
	}
}

func TestCompareFuncPanics(t *testing.T) {
	t.Run("nil comparator", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("nil comparator did not panic")
			}
		}()
		ptr.CompareFunc(ptr.To(1), ptr.To(1), nil)
	})
	t.Run("comparator panic", func(t *testing.T) {
		const sentinel = "compare panic"
		calls := 0
		defer func() {
			if got := recover(); got != sentinel || calls != 1 {
				t.Errorf("recovered %v after %d calls, want %q after one call", got, calls, sentinel)
			}
		}()
		ptr.CompareFunc(ptr.To(1), ptr.To(2), func(int, int) int { calls++; panic(sentinel) })
	})
}
