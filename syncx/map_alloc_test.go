package syncx_test

import (
	"runtime"
	"testing"

	"github.com/zhunkoff/go-ext/syncx"
)

func TestMapAllocations(t *testing.T) {
	t.Run("Scalar", func(t *testing.T) { testMapAllocations(t, 1, 2, 3, uint64(1<<40), uint64(1<<41)) })
	t.Run("StringReference", func(t *testing.T) {
		type record struct {
			Ptr   *int
			Slice []int
			Map   map[string]int
		}
		testMapAllocations(t, "a", "b", "c", record{new(int), []int{1}, map[string]int{"a": 1}}, record{})
	})
	t.Run("Interface", func(t *testing.T) { testMapAllocations[int, any](t, 1, 2, 3, []int{1}, (*int)(nil)) })
}

func testMapAllocations[K comparable, V any](t *testing.T, key, missing, other K, first, second V) {
	t.Helper()
	values := [2]V{second, first}
	populated := func() *syncx.Map[K, V] {
		return syncx.NewMap(map[K]V{key: first, other: first})
	}
	for _, tc := range []struct {
		name string
		run  func(*syncx.Map[K, V], V)
	}{
		{"GetHit", func(m *syncx.Map[K, V], _ V) { m.Get(key) }},
		{"GetMiss", func(m *syncx.Map[K, V], _ V) { m.Get(missing) }},
		{"SetExisting", func(m *syncx.Map[K, V], value V) { m.Set(key, value) }},
		{"SwapExisting", func(m *syncx.Map[K, V], value V) { m.Swap(key, value) }},
		{"GetOrSetExisting", func(m *syncx.Map[K, V], value V) { m.GetOrSet(key, value) }},
		{"UpdateExisting", func(m *syncx.Map[K, V], value V) { m.Update(key, func(V, bool) V { return value }) }},
		{"Len", func(m *syncx.Map[K, V], _ V) { m.Len() }},
		{"DeleteMiss", func(m *syncx.Map[K, V], _ V) { m.Delete(missing) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("Repeated", func(t *testing.T) {
				m := populated()
				next := 0
				assertNoAllocations(t, func() { tc.run(m, values[next]); next ^= 1 })
				assertValue(t, m.Len(), 2)
			})
			t.Run("FirstOnPopulated", func(t *testing.T) {
				maps := assertMapFirstOperationAllocations(t, populated, func(m *syncx.Map[K, V]) {
					tc.run(m, second)
				})
				for _, m := range maps {
					assertValue(t, m.Len(), 2)
				}
			})
		})
	}
	// Older Go versions may lazily allocate native map iterator bookkeeping.
	// Measure the first traversal of equivalent native storage as a baseline
	// so this cost does not conceal extra allocations by the wrapper.
	for _, tc := range []struct {
		name  string
		visit func(K, V) bool
	}{
		{"RangeFull", func(k K, v V) bool {
			runtime.KeepAlive(k)
			runtime.KeepAlive(v)
			return true
		}},
		{"RangeEarly", func(k K, v V) bool {
			runtime.KeepAlive(k)
			runtime.KeepAlive(v)
			return false
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("Repeated", func(t *testing.T) {
				m := populated()
				assertNoAllocations(t, func() { m.Range(tc.visit) })
			})
			t.Run("FirstOnPopulated", func(t *testing.T) {
				_, native := measureFirstMapOperation(t, func() map[K]V {
					m := make(map[K]V, 2)
					m[key], m[other] = first, first
					return m
				}, func(m map[K]V) {
					for k, v := range m {
						if !tc.visit(k, v) {
							break
						}
					}
				})
				_, wrapped := measureFirstMapOperation(t, populated, func(m *syncx.Map[K, V]) {
					m.Range(tc.visit)
				})
				if wrapped > native {
					t.Errorf("got %g allocations in %d first traversals, native map allocated %g", wrapped, allocationBatchSize, native)
				}
				t.Logf("first traversal: native %g, syncx %g allocations per %d calls", native, wrapped, allocationBatchSize)
			})
		})
	}
	// Verify the first insertion into reserved storage separately from native
	// map initialization or growth. Neither the fixture nor the callback is
	// allocated inside the measured batch.
	for _, tc := range []struct {
		name string
		run  func(*syncx.Map[K, V])
	}{
		{"SetMissingReserved", func(m *syncx.Map[K, V]) { m.Set(key, first) }},
		{"SwapMissingReserved", func(m *syncx.Map[K, V]) { m.Swap(key, first) }},
		{"GetOrSetMissingReserved", func(m *syncx.Map[K, V]) { m.GetOrSet(key, first) }},
		{"UpdateMissingReserved", func(m *syncx.Map[K, V]) { m.Update(key, func(V, bool) V { return first }) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			maps := assertMapFirstOperationAllocations(t, func() *syncx.Map[K, V] {
				return syncx.NewMapWithCapacity[K, V](16)
			}, tc.run)
			for _, m := range maps {
				assertEntry(t, m, key, first, true)
			}
		})
	}

	// Use distinct populated maps for each warmup and measurement call; a
	// repeated Delete or Clear on one map would mostly measure empty storage.
	for _, tc := range []struct {
		name      string
		run       func(*syncx.Map[K, V])
		populated bool
	}{
		{"DeleteHit", func(m *syncx.Map[K, V]) { m.Delete(key) }, true},
		{"ClearPopulated", func(m *syncx.Map[K, V]) { m.Clear() }, true},
		{"ClearEmpty", func(m *syncx.Map[K, V]) { m.Clear() }, false},
		{"GetZero", func(m *syncx.Map[K, V]) { m.Get(key) }, false},
		{"LenZero", func(m *syncx.Map[K, V]) { m.Len() }, false},
		{"RangeZero", func(m *syncx.Map[K, V]) { m.Range(func(K, V) bool { return true }) }, false},
		{"DeleteZero", func(m *syncx.Map[K, V]) { m.Delete(key) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			maps := assertMapFirstOperationAllocations(t, func() *syncx.Map[K, V] {
				if tc.populated {
					return syncx.NewMap(map[K]V{key: first})
				}
				return new(syncx.Map[K, V])
			}, tc.run)
			for _, m := range maps {
				assertValue(t, m.Len(), 0)
			}
		})
	}
}

// Every operation in both the warm-up and measured batch must run on a
// different, previously untouched Map. Construction is outside measurement.
func assertMapFirstOperationAllocations[K comparable, V any](t *testing.T, create func() *syncx.Map[K, V], run func(*syncx.Map[K, V])) []*syncx.Map[K, V] {
	t.Helper()
	maps, allocations := measureFirstMapOperation(t, create, run)
	if allocations != 0 {
		t.Errorf("got %g allocations in %d first operations, want 0", allocations, allocationBatchSize)
	}
	return maps
}

func measureFirstMapOperation[M any](t *testing.T, create func() M, run func(M)) ([]M, float64) {
	t.Helper()
	maps := make([]M, 2*allocationBatchSize)
	for i := range maps {
		maps[i] = create()
	}
	next := 0
	allocations := testing.AllocsPerRun(1, func() {
		for i := 0; i < allocationBatchSize; i++ {
			run(maps[next])
			next++
		}
	})
	assertValue(t, next, len(maps))
	return maps, allocations
}
