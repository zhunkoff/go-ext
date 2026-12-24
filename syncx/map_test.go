package syncx_test

import (
	"math"
	"testing"
	"time"

	"github.com/zhunkoff/go-ext/syncx"
)

func assertEntry[K comparable, V any](t *testing.T, m *syncx.Map[K, V], key K, want V, present bool) {
	t.Helper()
	got, ok := m.Get(key)
	assertMapResult(t, got, ok, want, present)
}

func assertMapResult[V any](t *testing.T, got V, ok bool, want V, present bool) {
	t.Helper()
	assertValue(t, got, want)
	if ok != present {
		t.Fatalf("presence = %v, want %v", ok, present)
	}
}

func exerciseMap[K comparable, V any](t *testing.T, key, other K, first, second V) {
	t.Helper()
	var zero V
	for _, tc := range []struct {
		name   string
		newMap func() *syncx.Map[K, V]
	}{
		{"Zero", func() *syncx.Map[K, V] { return new(syncx.Map[K, V]) }},
		{"NilInput", func() *syncx.Map[K, V] { return syncx.NewMap[K, V](nil) }},
		{"ZeroCapacity", func() *syncx.Map[K, V] { return syncx.NewMapWithCapacity[K, V](0) }},
		{"Reserved", func() *syncx.Map[K, V] { return syncx.NewMapWithCapacity[K, V](3) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.newMap()
			assertEntry(t, m, key, zero, false)
			assertValue(t, m.Len(), 0)
			assertValue(t, m.Snapshot(), map[K]V{})
			m.Range(func(K, V) bool { t.Fatal("empty Range invoked callback"); return false })
			got, ok := m.Delete(key)
			assertMapResult(t, got, ok, zero, false)
			m.Clear()

			// Every insertion path is also exercised before initialization,
			// and a stored zero value must report presence.
			for _, insert := range []func(){
				func() { m.Set(key, zero) },
				func() { got, ok := m.Swap(key, zero); assertMapResult(t, got, ok, zero, false) },
				func() { got, ok := m.GetOrSet(key, zero); assertMapResult(t, got, ok, zero, false) },
				func() {
					calls := 0
					result := m.Update(key, func(value V, ok bool) V {
						calls++
						assertMapResult(t, value, ok, zero, false)
						return zero
					})
					assertValue(t, calls, 1)
					assertValue(t, result, zero)
				},
			} {
				insert()
				assertEntry(t, m, key, zero, true)
				assertValue(t, m.Len(), 1)
				got, ok := m.GetOrSet(key, first)
				assertMapResult(t, got, ok, zero, true)
				got, ok = m.Swap(key, first)
				assertMapResult(t, got, ok, zero, true)
				assertEntry(t, m, key, first, true)
				got, ok = m.GetOrSet(key, second)
				assertMapResult(t, got, ok, first, true)
				got, ok = m.Swap(key, second)
				assertMapResult(t, got, ok, first, true)
				got, ok = m.GetOrSet(key, first)
				assertMapResult(t, got, ok, second, true)
				m.Set(key, first)
				assertEntry(t, m, key, first, true)
				m.Set(key, second)
				assertEntry(t, m, key, second, true)
				calls := 0
				assertValue(t, m.Update(key, func(value V, ok bool) V {
					calls++
					assertMapResult(t, value, ok, second, true)
					return first
				}), first)
				assertValue(t, calls, 1)
				assertEntry(t, m, key, first, true)
				assertEntry(t, m, other, zero, false)
				m.Set(other, second)
				assertValue(t, m.Len(), 2)
				got, ok = m.Delete(key)
				assertMapResult(t, got, ok, first, true)
				assertEntry(t, m, key, zero, false)
				assertValue(t, m.Len(), 1)
				got, ok = m.Delete(other)
				assertMapResult(t, got, ok, second, true)
				assertEntry(t, m, other, zero, false)
				assertValue(t, m.Len(), 0)
				m.Clear()
			}
			m.Set(key, first)
			// Exercise missing-key insertions when unrelated entries exist.
			got, ok = m.Swap(other, second)
			assertMapResult(t, got, ok, zero, false)
			assertEntry(t, m, other, second, true)
			m.Delete(other)
			got, ok = m.GetOrSet(other, second)
			assertMapResult(t, got, ok, second, false)
			assertEntry(t, m, other, second, true)
			m.Delete(other)
			calls := 0
			assertValue(t, m.Update(other, func(value V, ok bool) V {
				calls++
				assertMapResult(t, value, ok, zero, false)
				return second
			}), second)
			assertValue(t, calls, 1)
			want := map[K]V{key: first, other: second}
			assertValue(t, m.Snapshot(), want)
			seen := make(map[K]V)
			m.Range(func(k K, value V) bool {
				if _, ok := seen[k]; ok {
					t.Fatalf("duplicate key %v", k)
				}
				seen[k] = value
				return true
			})
			assertValue(t, seen, want)
			calls = 0
			m.Range(func(k K, value V) bool {
				calls++
				v, ok := want[k]
				assertMapResult(t, value, ok, v, true)
				return false
			})
			assertValue(t, calls, 1)
			assertValue(t, m.Snapshot(), want)
			m.Clear()
			assertValue(t, m.Len(), 0)
			assertEntry(t, m, key, zero, false)
			assertEntry(t, m, other, zero, false)
			m.Set(other, first)
			assertEntry(t, m, other, first, true)
		})
	}
}

func TestMapContract(t *testing.T) {
	t.Run("Scalar", func(t *testing.T) { exerciseMap(t, 1, 2, 10, 20) })
	t.Run("Pointer", func(t *testing.T) { a, b := 1, 2; exerciseMap(t, "a", "b", &a, &b) })
	t.Run("Struct", func(t *testing.T) {
		type key struct {
			ID   int
			Name string
		}
		type record struct {
			Number int
			Text   string
		}
		exerciseMap(t, key{1, "a"}, key{2, "b"}, record{3, "x"}, record{4, "y"})
	})
	t.Run("Slice", func(t *testing.T) { exerciseMap(t, [2]int{1, 2}, [2]int{2, 1}, []int{1}, []int{2}) })
	t.Run("Map", func(t *testing.T) { a, b := 1, 2; exerciseMap(t, &a, &b, map[int]int{1: 2}, map[int]int{2: 3}) })
	t.Run("Interface", func(t *testing.T) {
		exerciseMap[string, any](t, "a", "b", 42, "other type")
		exerciseMap[string, any](t, "a", "b", (*int)(nil), []int(nil))
	})
}

func TestMapConstructorsAndSnapshot(t *testing.T) {
	initial := map[int]int{1: 10, 2: 20}
	m := syncx.NewMap(initial)
	assertValue(t, m.Snapshot(), initial)
	initial[1] = 100
	delete(initial, 2)
	initial[3] = 30
	assertValue(t, m.Snapshot(), map[int]int{1: 10, 2: 20})
	m.Set(1, 40)
	m.Set(4, 50)
	assertValue(t, initial, map[int]int{1: 100, 3: 30})
	snapshot := m.Snapshot()
	snapshot[1] = 90
	delete(snapshot, 2)
	snapshot[5] = 60
	assertValue(t, m.Snapshot(), map[int]int{1: 40, 2: 20, 4: 50})
	m.Clear()
	m.Set(6, 70)
	assertValue(t, snapshot, map[int]int{1: 90, 4: 50, 5: 60})
	for _, m := range []*syncx.Map[int, int]{new(syncx.Map[int, int]), syncx.NewMap(map[int]int{}), syncx.NewMapWithCapacity[int, int](1), syncx.NewMapWithCapacity[int, int](0)} {
		assertValue(t, m.Len(), 0)
		m.Snapshot()[42] = 12 // even an empty snapshot must be writable and independent
		assertEntry(t, m, 42, 0, false)
		for i := 0; i < 128; i++ {
			m.Set(i, i)
		}
		assertValue(t, m.Len(), 128)
		for i := 0; i < 128; i++ {
			assertEntry(t, m, i, i, true)
		}
	}
	if got := recoverPanic(func() { syncx.NewMapWithCapacity[int, int](-1) }); got == nil {
		t.Fatal("negative capacity did not panic")
	}
}

func TestMapNativeKeySemantics(t *testing.T) {
	// Native maps treat NaN as unequal to itself and +0 and -0 as equal.
	m := syncx.NewMapWithCapacity[float64, int](4)
	m.Set(math.NaN(), 1)
	assertEntry(t, m, math.NaN(), 0, false)
	got, ok := m.Delete(math.NaN())
	assertMapResult(t, got, ok, 0, false)
	m.Set(math.NaN(), 2)
	m.Set(0, 3)
	got, ok = m.Swap(math.Copysign(0, -1), 4)
	assertMapResult(t, got, ok, 3, true)
	assertValue(t, m.Len(), 3)
	assertEntry(t, m, 0, 4, true)
	seen := make(map[int]bool)
	m.Range(func(_ float64, value int) bool { seen[value] = true; return true })
	assertValue(t, seen, map[int]bool{1: true, 2: true, 4: true})
	assertValue(t, len(m.Snapshot()), 3)
}

func TestMapAssignmentSemantics(t *testing.T) {
	type record struct {
		Number int
		Ptr    *int
		Slice  []int
		Map    map[string]int
	}
	number := 1
	input := record{10, &number, []int{2}, map[string]int{"a": 3}}
	m := syncx.NewMap(map[int]record{1: input})
	input.Number = 20
	*input.Ptr, input.Slice[0], input.Map["a"] = 4, 5, 6
	assertEntry(t, m, 1, record{10, &number, input.Slice, input.Map}, true)
	got := m.Snapshot()[1]
	got.Number = 30
	got.Slice[0] = 7
	got.Map["a"] = 8
	assertEntry(t, m, 1, record{10, &number, input.Slice, input.Map}, true)
	m.Range(func(_ int, value record) bool {
		if value.Ptr != &number || &value.Slice[0] != &input.Slice[0] {
			t.Error("Range changed reference identity")
		}
		value.Number = 40
		*value.Ptr = 9
		return true
	})
	m.Set(2, input)
	previous, ok := m.Swap(2, got)
	assertMapResult(t, previous, ok, input, true)
	if previous.Ptr != &number || &previous.Slice[0] != &input.Slice[0] {
		t.Fatal("Swap changed reference identity")
	}
	result := m.Update(2, func(current record, present bool) record {
		assertMapResult(t, current, present, got, true)
		current.Number++
		current.Map["a"] = 11
		return current
	})
	assertEntry(t, m, 2, result, true)
	if result.Number != 31 || number != 9 || input.Map["a"] != 11 {
		t.Fatalf("unexpected result %+v", result)
	}
	result.Number = 50
	previous, ok = m.Delete(2)
	assertMapResult(t, previous, ok, record{31, &number, input.Slice, input.Map}, true)
}

type mapRecoveryObservation[K comparable, V any] struct {
	before, after map[K]V
	removed       V
	ok            bool
}

// Run the recovery check in a goroutine with a deadline, so a leaked read or
// write lock does not hang the suite. Check both the old state and reuse.
func verifyRecoveredMap[K comparable, V any](t *testing.T, m *syncx.Map[K, V], want map[K]V, key K, value V) {
	t.Helper()
	done := make(chan mapRecoveryObservation[K, V], 1)
	go func() {
		before := m.Snapshot()
		m.Set(key, value)
		removed, ok := m.Delete(key)
		m.Clear()
		m.Update(key, func(V, bool) V { return value })
		done <- mapRecoveryObservation[K, V]{before, m.Snapshot(), removed, ok}
	}()
	select {
	case got := <-done:
		assertValue(t, got.before, want)
		assertMapResult(t, got.removed, got.ok, value, true)
		assertValue(t, got.after, map[K]V{key: value})
	case <-time.After(5 * time.Second):
		t.Fatal("operations after recovery did not complete")
	}
}

func TestMapCallbackPanics(t *testing.T) {
	marker := new(int)
	for _, populated := range []bool{false, true} {
		for _, tc := range []struct {
			name string
			call func(*syncx.Map[int, int])
			want any
		}{
			{"UpdatePanic", func(m *syncx.Map[int, int]) { m.Update(1, func(int, bool) int { panic(marker) }) }, marker},
			{"UpdateNil", func(m *syncx.Map[int, int]) { m.Update(1, nil) }, nil},
			{"RangeNil", func(m *syncx.Map[int, int]) { m.Range(nil) }, nil},
		} {
			name := "Empty/" + tc.name
			if populated {
				name = "Present/" + tc.name
			}
			t.Run(name, func(t *testing.T) {
				initial := map[int]int{}
				if populated {
					initial[1], initial[2] = 10, 20
				}
				m := syncx.NewMap(initial)
				got := recoverPanic(func() { tc.call(m) })
				if got == nil || tc.want != nil && got != tc.want {
					t.Fatalf("unexpected panic %v", got)
				}
				verifyRecoveredMap(t, m, initial, 1, 30)
			})
		}
	}
	t.Run("RangePanic", func(t *testing.T) {
		initial := map[int]int{1: 10, 2: 20}
		m := syncx.NewMap(initial)
		calls := 0
		got := recoverPanic(func() { m.Range(func(int, int) bool { calls++; panic(marker) }) })
		if got != marker || calls != 1 {
			t.Fatalf("panic %v after %d calls", got, calls)
		}
		verifyRecoveredMap(t, m, initial, 1, 30)
	})
	t.Run("RangeEarlyExit", func(t *testing.T) {
		initial := map[int]int{1: 10, 2: 20}
		m := syncx.NewMap(initial)
		m.Range(func(int, int) bool { return false })
		verifyRecoveredMap(t, m, initial, 1, 30)
	})
	t.Run("ReferencedObjects", func(t *testing.T) {
		type record struct {
			Value int
			Ptr   *int
		}
		n := 1
		initial := map[int]record{1: {10, &n}}
		for _, operation := range []func(*syncx.Map[int, record]){
			func(m *syncx.Map[int, record]) {
				m.Update(1, func(v record, _ bool) record { v.Value = 20; *v.Ptr++; panic(marker) })
			},
			func(m *syncx.Map[int, record]) {
				m.Range(func(_ int, v record) bool { v.Value = 20; *v.Ptr++; panic(marker) })
			},
		} {
			m := syncx.NewMap(initial)
			before := n
			if got := recoverPanic(func() { operation(m) }); got != marker {
				t.Fatalf("panic %v", got)
			}
			if n != before+1 {
				t.Fatal("reference mutation lost")
			}
			verifyRecoveredMap(t, m, initial, 1, record{})
		}
	})
}
