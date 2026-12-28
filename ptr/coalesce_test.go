package ptr_test

import (
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func TestCoalesceNil(t *testing.T) {
	var p *int
	var nilSlice []*int
	for _, tc := range []struct {
		name string
		got  *int
	}{
		{"no arguments", ptr.Coalesce[int]()},
		{"nil pointer", ptr.Coalesce(p)},
		{"explicit nil", ptr.Coalesce[int](nil)},
		{"all nil", ptr.Coalesce[int](nil, nil, nil)},
		{"nil slice", ptr.Coalesce(nilSlice...)},
		{"empty slice", ptr.Coalesce([]*int{}...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != nil {
				t.Fatalf("Coalesce returned %p, want nil", tc.got)
			}
		})
	}
}

func TestCoalesceOrder(t *testing.T) {
	a, b := ptr.To(1), ptr.To(2)
	for _, tc := range []struct {
		name     string
		pointers []*int
		want     *int
	}{
		{"single", []*int{a}, a},
		{"multiple", []*int{a, b}, a},
		{"reversed", []*int{b, a}, b},
		{"first", []*int{a, nil, b}, a},
		{"middle", []*int{nil, a, nil, b}, a},
		{"last", []*int{nil, nil, b}, b},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ptr.Coalesce(tc.pointers...); got != tc.want {
				t.Fatalf("Coalesce returned %p, want %p", got, tc.want)
			}
		})
	}
}

func checkCoalesceValues[T any](t *testing.T, first, second T) {
	t.Helper()
	a, b := ptr.To(first), ptr.To(second)
	if got := ptr.Coalesce(nil, a, b); got != a {
		t.Fatalf("Coalesce returned %p, want %p", got, a)
	}
	if got := ptr.Coalesce[T](nil, b, a); got != b {
		t.Fatalf("Coalesce reversed returned %p, want %p", got, b)
	}
}

func TestCoalesceValues(t *testing.T) {
	type id int
	type record struct{ Value int }
	checkCoalesceValues(t, 0, 1)
	checkCoalesceValues(t, false, true)
	checkCoalesceValues(t, "", "one")
	checkCoalesceValues(t, id(0), id(1))
	checkCoalesceValues(t, record{}, record{1})
	checkCoalesceValues[[]int](t, nil, []int{1})
	checkCoalesceValues[map[int]int](t, nil, map[int]int{1: 2})
	checkCoalesceValues[*int](t, nil, ptr.To(1))
	checkCoalesceValues[chan int](t, nil, make(chan int))
	checkCoalesceValues[func()](t, nil, func() {})
	checkCoalesceValues[any](t, nil, 1)
	checkCoalesceValues[any](t, (*int)(nil), "value")
}

func TestCoalesceAliasing(t *testing.T) {
	a, b := 1, 2
	pointers := []*int{nil, &a, nil, &b}
	before := append([]*int(nil), pointers...)
	got := ptr.Coalesce(pointers...)
	if got != &a || a != 1 || b != 2 {
		t.Fatal("Coalesce changed values or returned the wrong pointer")
	}
	for i, p := range pointers {
		if p != before[i] {
			t.Fatalf("Coalesce changed supplied pointer at index %d", i)
		}
	}
	*got = 3
	if a != 3 || b != 2 {
		t.Fatal("mutation through selected pointer changed the wrong value")
	}
	a = 4
	if *got != 4 {
		t.Fatal("mutation through original pointer was lost")
	}
}

func TestCoalesceArgumentEvaluation(t *testing.T) {
	calls := 0
	argument := func(v int) *int { calls++; return ptr.To(v) }
	got := ptr.Coalesce(argument(1), argument(2), argument(3))
	if got == nil || *got != 1 || calls != 3 {
		t.Fatal("all argument expressions must be evaluated before Coalesce")
	}
}
