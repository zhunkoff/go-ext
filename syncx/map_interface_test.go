//go:build go1.20

package syncx_test

import (
	"testing"

	"github.com/zhunkoff/go-ext/syncx"
)

func TestMapInterfaceKeys(t *testing.T) {
	exerciseMap[any, int](t, 1, "1", 10, 20)
	exerciseMap[any, int](t, nil, (*int)(nil), 10, 20)
	// Go 1.20 permits interface keys as comparable type arguments. Invalid
	// dynamic keys must panic according to native map semantics, on both
	// empty and populated maps, and release either kind of lock.
	bad := []int{1}
	for _, tc := range []struct {
		name string
		call func(*syncx.Map[any, int])
	}{
		{"Get", func(m *syncx.Map[any, int]) { m.Get(bad) }},
		{"Set", func(m *syncx.Map[any, int]) { m.Set(bad, 1) }},
		{"Delete", func(m *syncx.Map[any, int]) { m.Delete(bad) }},
		{"Swap", func(m *syncx.Map[any, int]) { m.Swap(bad, 1) }},
		{"GetOrSet", func(m *syncx.Map[any, int]) { m.GetOrSet(bad, 1) }},
		{"Update", func(m *syncx.Map[any, int]) {
			m.Update(bad, func(int, bool) int { t.Error("invalid key reached callback"); return 1 })
		}},
	} {
		for _, populated := range []bool{false, true} {
			name := "Empty/" + tc.name
			if populated {
				name = "Populated/" + tc.name
			}
			t.Run(name, func(t *testing.T) {
				initial := map[any]int{}
				if populated {
					initial["valid"] = 7
				}
				m := syncx.NewMap(initial)
				if got := recoverPanic(func() { tc.call(m) }); got == nil {
					t.Fatal("invalid dynamic key did not panic")
				}
				verifyRecoveredMap[any, int](t, m, initial, "new", 11)
			})
		}
	}
}
