package ptr_test

import (
	"math"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func checkEqual[T comparable](t *testing.T, a, b *T, want bool) {
	t.Helper()
	if got := ptr.Equal(a, b); got != want {
		t.Errorf("Equal(%v, %v) = %t, want %t", a, b, got, want)
	}
}

func TestEqualNil(t *testing.T) {
	if !ptr.Equal[int](nil, nil) {
		t.Fatal("two nil pointers must compare equal")
	}
	for _, value := range []int{0, 1} {
		p := ptr.To(value)
		checkEqual(t, nil, p, false)
		checkEqual(t, p, nil, false)
	}
	var p *int
	checkEqual(t, p, p, true)
}

func testEqualValues[T comparable](t *testing.T, first, second T) {
	t.Helper()
	checkEqual(t, ptr.To(first), ptr.To(first), true)
	checkEqual(t, ptr.To(first), ptr.To(second), false)
	a := ptr.To(first)
	checkEqual(t, a, a, true)
}

func TestEqualComparableValues(t *testing.T) {
	type id int
	type record struct {
		ID   id
		Name string
	}
	testEqualValues(t, false, true)
	testEqualValues(t, 1, 2)
	testEqualValues(t, "one", "two")
	testEqualValues(t, id(1), id(2))
	testEqualValues(t, [2]int{1, 2}, [2]int{1, 3})
	testEqualValues(t, record{1, "one"}, record{1, "two"})
	a, b := ptr.To(1), ptr.To(1)
	testEqualValues(t, a, b)
	checkEqual(t, ptr.To[*int](nil), ptr.To[*int](nil), true)
	checkEqual(t, ptr.To(a), ptr.To[*int](nil), false)
	testEqualValues(t, [1]*int{a}, [1]*int{b})
	type nested struct{ Value *int }
	testEqualValues(t, nested{a}, nested{b})
}

func TestEqualFloatingPoint(t *testing.T) {
	testEqualValues(t, 1.25, 2.5)
	checkEqual(t, ptr.To(0.0), ptr.To(math.Copysign(0, -1)), true)
	nan := ptr.To(math.NaN())
	checkEqual(t, nan, ptr.To(math.NaN()), false)
	checkEqual(t, nan, nan, false)
	checkEqual(t, nan, ptr.To(1.0), false)
}
