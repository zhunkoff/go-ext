//go:build go1.21

package ptr_test

import (
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

// Go 1.20 relaxed comparable constraint satisfaction. Go 1.21 and later
// also support selecting the language version for a file via a build tag.
func TestEqualInterfaceValues(t *testing.T) {
	testEqualValues[any](t, 1, 2)
	testEqualValues[any](t, 1, "1")
	testEqualValues[any](t, nil, (*int)(nil))
	checkEqual(t, ptr.To[any]([]int{1}), ptr.To[any](1), false)
	bad := ptr.To[any]([]int{1})
	checkEqual(t, nil, bad, false)
	checkEqual(t, bad, nil, false)
	checkEqual[any](t, nil, nil, true)

	type record struct{ Value any }
	testEqualValues(t, record{1}, record{"1"})
	for _, tc := range []struct {
		name    string
		compare func() bool
	}{
		{"distinct pointers", func() bool { return ptr.Equal(bad, ptr.To[any]([]int{1})) }},
		{"same pointer", func() bool { return ptr.Equal(bad, bad) }},
		{"nested interface", func() bool { return ptr.Equal(ptr.To(record{[]int{1}}), ptr.To(record{[]int{1}})) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("ordinary equality must propagate a panic")
				}
			}()
			tc.compare()
		})
	}
}
