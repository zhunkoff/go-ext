package ptr_test

import (
	"math"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

// Each group contains equivalent values; groups appear in increasing order.
// Include two nil pointers and exercise every ordered pair in both directions.
func checkCompareGroups[T ptr.Ordered](t *testing.T, groups ...[]T) {
	t.Helper()
	pointers := [][]*T{{nil, nil}}
	for _, group := range groups {
		var values []*T
		for _, value := range group {
			values = append(values, ptr.To(value))
		}
		pointers = append(pointers, values)
	}
	for i, left := range pointers {
		for j, right := range pointers {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			for _, a := range left {
				for _, b := range right {
					if got := ptr.Compare(a, b); got != want {
						t.Errorf("Compare(%v, %v) in groups %d and %d returned %d, want %d", a, b, i, j, got, want)
					}
				}
			}
		}
	}
}

func checkCompareIncreasing[T ptr.Ordered](t *testing.T, values ...T) {
	t.Helper()
	groups := make([][]T, len(values))
	for i, value := range values {
		groups[i] = []T{value, value}
	}
	checkCompareGroups(t, groups...)
}

func TestCompareNil(t *testing.T) {
	if ptr.Compare[int](nil, nil) != 0 {
		t.Fatal("nil pointers must compare equivalent")
	}
	zero := ptr.To(0)
	if ptr.Compare(nil, zero) != -1 || ptr.Compare(zero, nil) != 1 {
		t.Fatal("nil must be smaller than a pointer to zero")
	}
}

func TestCompareIntegers(t *testing.T) {
	type score int64
	type address uintptr
	checkCompareIncreasing[int](t, math.MinInt, -1, 0, 1, math.MaxInt)
	checkCompareIncreasing[int8](t, math.MinInt8, -1, 0, 1, math.MaxInt8)
	checkCompareIncreasing[int16](t, math.MinInt16, -1, 0, 1, math.MaxInt16)
	checkCompareIncreasing[int32](t, math.MinInt32, -1, 0, 1, math.MaxInt32)
	checkCompareIncreasing[int64](t, math.MinInt64, -1, 0, 1, math.MaxInt64)
	checkCompareIncreasing[uint](t, 0, 1, math.MaxUint)
	checkCompareIncreasing[uint8](t, 0, 1, math.MaxUint8)
	checkCompareIncreasing[uint16](t, 0, 1, math.MaxUint16)
	checkCompareIncreasing[uint32](t, 0, 1, math.MaxUint32)
	checkCompareIncreasing[uint64](t, 0, 1, math.MaxUint64)
	checkCompareIncreasing[uintptr](t, 0, 1, ^uintptr(0))
	checkCompareIncreasing[score](t, math.MinInt64, 0, math.MaxInt64)
	checkCompareIncreasing[address](t, 0, 1, ^address(0))
}

func TestCompareStrings(t *testing.T) {
	type name string
	checkCompareIncreasing(t, "", "a", "aa", "b", "é")
	checkCompareIncreasing[name](t, "", "a", "z")
}

func checkCompareFloat[T ~float32 | ~float64](t *testing.T, nan1, nan2, negativeZero, positiveZero, negInf, posInf T) {
	t.Helper()
	checkCompareGroups(t, []T{nan1, nan2}, []T{negInf}, []T{-3.5}, []T{negativeZero, positiveZero}, []T{2.25}, []T{posInf})
	nan := ptr.To(nan1)
	if ptr.Compare(nan, nan) != 0 || ptr.Equal(nan, nan) || ptr.Equal(nan, ptr.To(nan2)) {
		t.Fatal("NaN ordering equivalence must coexist with ordinary Go equality")
	}
	if ptr.Compare(nil, nan) != -1 || ptr.Compare(nan, nil) != 1 {
		t.Fatal("nil must be smaller than NaN pointer")
	}
}

func TestCompareFloats(t *testing.T) {
	type small float32
	type large float64
	nan32, other32 := math.Float32frombits(0x7fc00001), math.Float32frombits(0xffc00002)
	nan64, other64 := math.Float64frombits(0x7ff8000000000001), math.Float64frombits(0xfff8000000000002)
	negativeZero := math.Copysign(0, -1)
	negInf, posInf := math.Inf(-1), math.Inf(1)
	checkCompareFloat(t, nan32, other32, float32(negativeZero), float32(0), float32(negInf), float32(posInf))
	checkCompareFloat(t, nan64, other64, negativeZero, float64(0), negInf, posInf)
	checkCompareFloat(t, small(nan32), small(other32), small(negativeZero), small(0), small(negInf), small(posInf))
	checkCompareFloat(t, large(nan64), large(other64), large(negativeZero), large(0), large(negInf), large(posInf))
}

func TestCompareTransitiveOrdering(t *testing.T) {
	values := []*float64{nil, ptr.To(math.NaN()), ptr.To(-math.NaN()), ptr.To(math.Inf(-1)), ptr.To(-1.0), ptr.To(math.Copysign(0, -1)), ptr.To(0.0), ptr.To(1.0), ptr.To(math.Inf(1))}
	for _, a := range values {
		for _, b := range values {
			ab := ptr.Compare(a, b)
			if ab != -ptr.Compare(b, a) {
				t.Fatal("comparison reversal failed")
			}
			for _, c := range values {
				bc, ac := ptr.Compare(b, c), ptr.Compare(a, c)
				if ab <= 0 && bc <= 0 && (ac > 0 || ((ab < 0 || bc < 0) && ac == 0)) {
					t.Fatal("comparison is not transitive")
				}
			}
		}
	}
}
