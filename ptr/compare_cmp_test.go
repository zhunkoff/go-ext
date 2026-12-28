//go:build go1.21

package ptr_test

import (
	"cmp"
	"math"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func checkCmpAgreement[T ptr.Ordered](t *testing.T, values ...T) {
	t.Helper()
	for _, a := range values {
		for _, b := range values {
			if got, want := ptr.Compare(&a, &b), cmp.Compare(a, b); got != want {
				t.Errorf("Compare(%v, %v) = %d, cmp.Compare = %d", a, b, got, want)
			}
		}
	}
}

func TestCompareCmpAgreement(t *testing.T) {
	type namedFloat float64
	checkCmpAgreement[int](t, math.MinInt, 0, math.MaxInt)
	checkCmpAgreement[int8](t, math.MinInt8, 0, math.MaxInt8)
	checkCmpAgreement[int16](t, math.MinInt16, 0, math.MaxInt16)
	checkCmpAgreement[int32](t, math.MinInt32, 0, math.MaxInt32)
	checkCmpAgreement[int64](t, math.MinInt64, 0, math.MaxInt64)
	checkCmpAgreement[uint](t, 0, 1, math.MaxUint)
	checkCmpAgreement[uint8](t, 0, 1, math.MaxUint8)
	checkCmpAgreement[uint16](t, 0, 1, math.MaxUint16)
	checkCmpAgreement[uint32](t, 0, 1, math.MaxUint32)
	checkCmpAgreement[uint64](t, 0, 1, math.MaxUint64)
	checkCmpAgreement[uintptr](t, 0, 1, ^uintptr(0))
	checkCmpAgreement(t, "", "a", "aa", "b", "é")
	checkCmpAgreement(t, math.NaN(), -math.NaN(), math.Inf(-1), -1.0, math.Copysign(0, -1), 0.0, 1.0, math.Inf(1))
	checkCmpAgreement(t, float32(math.NaN()), -float32(math.NaN()), float32(math.Inf(-1)), float32(-1), float32(math.Copysign(0, -1)), float32(0), float32(1), float32(math.Inf(1)))
	checkCmpAgreement(t, namedFloat(math.NaN()), namedFloat(math.Inf(-1)), namedFloat(-1), namedFloat(math.Copysign(0, -1)), namedFloat(0), namedFloat(1), namedFloat(math.Inf(1)))
}
