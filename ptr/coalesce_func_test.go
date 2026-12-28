package ptr_test

import (
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func TestCoalesceFuncNil(t *testing.T) {
	var callbacks []func() *int
	if ptr.CoalesceFunc[int]() != nil || ptr.CoalesceFunc(callbacks...) != nil || ptr.CoalesceFunc([]func() *int{}...) != nil {
		t.Fatal("empty callback lists must return nil")
	}
	calls := 0
	missing := func() *int { calls++; return nil }
	if ptr.CoalesceFunc(missing) != nil || calls != 1 {
		t.Fatal("single missing source must be invoked once")
	}
	calls = 0
	if ptr.CoalesceFunc(missing, missing, missing) != nil || calls != 3 {
		t.Fatal("all missing sources must be invoked once per position")
	}
}

func TestCoalesceFuncOrder(t *testing.T) {
	a, b := ptr.To(1), ptr.To(2)
	for _, tc := range []struct {
		name   string
		values []*int
		want   *int
		order  []int
	}{
		{"single", []*int{a}, a, []int{0}},
		{"first", []*int{a, nil, b}, a, []int{0}},
		{"middle", []*int{nil, a, nil, b}, a, []int{0, 1}},
		{"last", []*int{nil, nil, b}, b, []int{0, 1, 2}},
		{"all missing", []*int{nil, nil, nil}, nil, []int{0, 1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var order []int
			callbacks := make([]func() *int, len(tc.values))
			for i, v := range tc.values {
				i, v := i, v
				callbacks[i] = func() *int { order = append(order, i); return v }
			}
			if got := ptr.CoalesceFunc(callbacks...); got != tc.want || !reflect.DeepEqual(order, tc.order) {
				t.Fatalf("got %p with order %v, want %p with order %v", got, order, tc.want, tc.order)
			}
		})
	}
	calls := 0
	repeated := func() *int {
		calls++
		if calls == 2 {
			return a
		}
		return nil
	}
	if got := ptr.CoalesceFunc(repeated, repeated, repeated); got != a || calls != 2 {
		t.Fatal("callback occurrences must be invoked once per reached position")
	}
}

func checkCoalesceFuncValues[T any](t *testing.T, first, second T) {
	t.Helper()
	a, b := ptr.To(first), ptr.To(second)
	calls := 0
	got := ptr.CoalesceFunc(func() *T { calls++; return nil }, func() *T { calls++; return a }, func() *T { calls++; return b })
	if got != a || calls != 2 {
		t.Fatalf("got %p after %d calls, want %p after two calls", got, calls, a)
	}
	if got := ptr.CoalesceFunc[T](func() *T { return b }, nil); got != b {
		t.Fatal("explicit type argument did not select the pointer")
	}
}

func TestCoalesceFuncValues(t *testing.T) {
	type id int
	type record struct{ Value int }
	checkCoalesceFuncValues(t, 0, 1)
	checkCoalesceFuncValues(t, false, true)
	checkCoalesceFuncValues(t, "", "one")
	checkCoalesceFuncValues(t, id(0), id(1))
	checkCoalesceFuncValues(t, record{}, record{1})
	checkCoalesceFuncValues[[]int](t, nil, []int{1})
	checkCoalesceFuncValues[map[int]int](t, nil, map[int]int{1: 2})
	checkCoalesceFuncValues[*int](t, nil, ptr.To(1))
	checkCoalesceFuncValues[chan int](t, nil, make(chan int))
	checkCoalesceFuncValues[func()](t, nil, func() {})
	checkCoalesceFuncValues[any](t, nil, 1)
	checkCoalesceFuncValues[any](t, (*int)(nil), "value")
}

func TestCoalesceFuncAliasing(t *testing.T) {
	value := 1
	got := ptr.CoalesceFunc(func() *int { return &value })
	if got != &value {
		t.Fatal("pointer identity was lost")
	}
	*got = 2
	if value != 2 {
		t.Fatal("mutation through result was lost")
	}
	value = 3
	if *got != 3 {
		t.Fatal("mutation through source was lost")
	}
}

func TestCoalesceFuncPanics(t *testing.T) {
	t.Run("reached nil callback", func(t *testing.T) {
		calls := 0
		defer func() {
			if got := recover(); got == nil || calls != 1 {
				t.Errorf("recovered %v after %d calls, want panic after one reached callback", got, calls)
			}
		}()
		ptr.CoalesceFunc(func() *int { calls++; return nil }, nil, func() *int { calls++; return ptr.To(1) })
	})
	t.Run("callback panic", func(t *testing.T) {
		const sentinel = "source panic"
		var order []int
		defer func() {
			if got := recover(); got != sentinel || !reflect.DeepEqual(order, []int{1, 2}) {
				t.Errorf("recovered %v with order %v, want %q and [1 2]", got, order, sentinel)
			}
		}()
		ptr.CoalesceFunc(func() *int { order = append(order, 1); return nil }, func() *int { order = append(order, 2); panic(sentinel) }, func() *int { order = append(order, 3); return ptr.To(1) })
	})
	t.Run("unreached callbacks", func(t *testing.T) {
		p := ptr.To(0)
		calls := 0
		got := ptr.CoalesceFunc(func() *int { calls++; return p }, nil, func() *int { calls++; panic("unexpected invocation") })
		if got != p || calls != 1 {
			t.Fatal("later callbacks must be skipped")
		}
	})
}

func TestCoalesceFuncArgumentEvaluation(t *testing.T) {
	var order []int
	argument := func(v int) func() *int {
		order = append(order, v)
		return func() *int { order = append(order, v+10); return ptr.To(v) }
	}
	got := ptr.CoalesceFunc(argument(1), argument(2), argument(3))
	if got == nil || *got != 1 || !reflect.DeepEqual(order, []int{1, 2, 3, 11}) {
		t.Fatalf("unexpected argument/body evaluation order: %v", order)
	}
}
