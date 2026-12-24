package syncx_test

import (
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"github.com/zhunkoff/go-ext/syncx"
)

type mapBenchmarkValue struct{ First, Second uint64 }

// Each case has two complete sets of keys (present and absent) and two
// preconstructed values. Use the same types and sizes in both benchmark suites.
func mapBenchmarkCases(b *testing.B, comparative bool) {
	for _, size := range []int{64, 4096} {
		keys := make([]int, 2*size)
		for i := range keys {
			keys[i] = i
		}
		mapBenchmarkCase(b, fmt.Sprintf("IntUint64/N%d", size), keys, uint64(1<<40), uint64(1<<41), comparative)
	}
	keys := make([]string, 8192)
	for i := range keys {
		keys[i] = "key-" + strconv.Itoa(i)
	}
	a, z := 1, 2
	mapBenchmarkCase(b, "StringPointer/N4096", keys, &a, &z, comparative)
	mapBenchmarkCase(b, "StringStruct16/N4096", keys, mapBenchmarkValue{1, 2}, mapBenchmarkValue{3, 4}, comparative)
}

func BenchmarkMapOperations(b *testing.B) {
	mapBenchmarkCases(b, false)
	benchmarkMapSparseTraversal(b)
	benchmarkMapFirstTraversal(b)
}
func BenchmarkMapComparison(b *testing.B) { mapBenchmarkCases(b, true) }

func mapBenchmarkCase[K comparable, V any](b *testing.B, name string, keys []K, first, second V, comparative bool) {
	b.Run(name, func(b *testing.B) {
		initial := make(map[K]V, len(keys)/2)
		for _, key := range keys[:len(keys)/2] {
			initial[key] = first
		}
		if comparative {
			benchmarkMapComparison(b, initial, keys, first, second)
			return
		}
		benchmarkMapOperations(b, initial, keys, first, second)
	})
}

var constructedMap any
var mapSnapshot any

func benchmarkMapSparseTraversal(b *testing.B) {
	const peak = 1 << 18
	for _, tc := range []struct {
		name   string
		create func() *syncx.Map[int, uint64]
	}{
		{"Compact", func() *syncx.Map[int, uint64] {
			return syncx.NewMap(map[int]uint64{0: 1})
		}},
		{fmt.Sprintf("SparsePeak%d", peak), func() *syncx.Map[int, uint64] {
			m := syncx.NewMapWithCapacity[int, uint64](peak)
			for key := 0; key < peak; key++ {
				m.Set(key, uint64(key+1))
			}
			for key := 1; key < peak; key++ {
				m.Delete(key)
			}
			return m
		}},
	} {
		b.Run("IntUint64/N1/"+tc.name, func(b *testing.B) {
			m := tc.create()
			if m.Len() != 1 {
				b.Fatalf("fixture contains %d entries, want 1", m.Len())
			}
			if value, ok := m.Get(0); !ok || value != 1 {
				b.Fatalf("fixture key 0 contains %d, %v, want 1, true", value, ok)
			}
			for _, op := range []struct {
				name string
				run  func()
			}{
				{"Len", func() { runtime.KeepAlive(m.Len()) }},
				{"Snapshot", func() { mapSnapshot = m.Snapshot() }},
				{"RangeFull", func() {
					m.Range(func(key int, value uint64) bool {
						runtime.KeepAlive(key)
						runtime.KeepAlive(value)
						return true
					})
				}},
				{"RangeEarly", func() {
					m.Range(func(key int, value uint64) bool {
						runtime.KeepAlive(key)
						runtime.KeepAlive(value)
						return false
					})
				}},
			} {
				b.Run(op.name, func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						op.run()
					}
					b.StopTimer()
					mapSnapshot = nil
				})
			}
		})
	}
}

func benchmarkMapFirstTraversal(b *testing.B) {
	// This small pointer-free map exposes lazy iterator bookkeeping on Go
	// versions that allocate it. Native and wrapped fixtures start with the
	// same entries and are traversed exactly once outside construction.
	initial := map[int]uint64{0: 1, 1: 2}
	for _, tc := range []struct {
		name  string
		visit func(int, uint64) bool
	}{
		{"RangeFull", func(key int, value uint64) bool {
			runtime.KeepAlive(key)
			runtime.KeepAlive(value)
			return true
		}},
		{"RangeEarly", func(key int, value uint64) bool {
			runtime.KeepAlive(key)
			runtime.KeepAlive(value)
			return false
		}},
	} {
		b.Run("IntUint64/N2/FirstTraversal/"+tc.name, func(b *testing.B) {
			b.Run("Native", func(b *testing.B) {
				benchmarkMapBatches(b, func() map[int]uint64 {
					m := make(map[int]uint64, len(initial))
					for key, value := range initial {
						m[key] = value
					}
					return m
				}, func(m map[int]uint64) {
					for key, value := range m {
						if !tc.visit(key, value) {
							break
						}
					}
				})
			})
			b.Run("Map", func(b *testing.B) {
				benchmarkMapBatches(b, func() *syncx.Map[int, uint64] {
					return syncx.NewMap(initial)
				}, func(m *syncx.Map[int, uint64]) {
					m.Range(tc.visit)
				})
			})
		})
	}
}

func benchmarkMapOperations[K comparable, V any](b *testing.B, initial map[K]V, keys []K, first, second V) {
	size := len(initial)
	key, missing := keys[0], keys[size]
	values := [2]V{second, first}
	for _, tc := range []struct {
		name   string
		create func() *syncx.Map[K, V]
	}{
		{"NewMap", func() *syncx.Map[K, V] { return syncx.NewMap(initial) }},
		{"NewMapNil", func() *syncx.Map[K, V] { return syncx.NewMap[K, V](nil) }},
		{"NewMapWithCapacity", func() *syncx.Map[K, V] { return syncx.NewMapWithCapacity[K, V](size) }},
		{"NewMapWithZeroCapacity", func() *syncx.Map[K, V] { return syncx.NewMapWithCapacity[K, V](0) }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				constructedMap = tc.create()
			}
			b.StopTimer()
			constructedMap = nil
		})
	}
	for _, tc := range []struct {
		name string
		run  func(*syncx.Map[K, V], int)
	}{
		{"GetHit", func(m *syncx.Map[K, V], i int) { value, _ := m.Get(keys[i%size]); runtime.KeepAlive(value) }},
		{"GetMiss", func(m *syncx.Map[K, V], i int) { value, _ := m.Get(keys[size+i%size]); runtime.KeepAlive(value) }},
		{"SetExisting", func(m *syncx.Map[K, V], i int) { m.Set(key, values[i%2]) }},
		{"DeleteMiss", func(m *syncx.Map[K, V], _ int) { value, _ := m.Delete(missing); runtime.KeepAlive(value) }},
		{"SwapExisting", func(m *syncx.Map[K, V], i int) { value, _ := m.Swap(key, values[i%2]); runtime.KeepAlive(value) }},
		{"GetOrSetExisting", func(m *syncx.Map[K, V], i int) { value, _ := m.GetOrSet(key, values[i%2]); runtime.KeepAlive(value) }},
		{"UpdateExisting", func(m *syncx.Map[K, V], i int) {
			value := m.Update(key, func(V, bool) V { return values[i%2] })
			runtime.KeepAlive(value)
		}},
		{"Len", func(m *syncx.Map[K, V], _ int) { n := m.Len(); runtime.KeepAlive(n) }},
		{"RangeFull", func(m *syncx.Map[K, V], _ int) {
			m.Range(func(k K, value V) bool { runtime.KeepAlive(k); runtime.KeepAlive(value); return true })
		}},
		{"RangeEarly", func(m *syncx.Map[K, V], _ int) {
			m.Range(func(k K, value V) bool { runtime.KeepAlive(k); runtime.KeepAlive(value); return false })
		}},
		{"Snapshot", func(m *syncx.Map[K, V], _ int) { mapSnapshot = m.Snapshot() }},
	} {
		b.Run(tc.name, func(b *testing.B) {
			m := syncx.NewMap(initial)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tc.run(m, i)
			}
			b.StopTimer()
			mapSnapshot = nil
		})
	}
	// Use one independent fixture per measured call for destructive operations.
	// The bounded batches exclude construction and avoid unbounded live maps.
	reserved := func() *syncx.Map[K, V] {
		m := syncx.NewMapWithCapacity[K, V](2 * size)
		for k, v := range initial {
			m.Set(k, v)
		}
		return m
	}
	for _, tc := range []struct {
		name   string
		create func() *syncx.Map[K, V]
		run    func(*syncx.Map[K, V])
	}{
		{"SetMissingReserved", reserved, func(m *syncx.Map[K, V]) { m.Set(missing, second) }},
		{"SwapMissingReserved", reserved, func(m *syncx.Map[K, V]) { m.Swap(missing, second) }},
		{"GetOrSetMissingReserved", reserved, func(m *syncx.Map[K, V]) { m.GetOrSet(missing, second) }},
		{"UpdateMissingReserved", reserved, func(m *syncx.Map[K, V]) { m.Update(missing, func(V, bool) V { return second }) }},
		{"DeleteHit", func() *syncx.Map[K, V] { return syncx.NewMap(initial) }, func(m *syncx.Map[K, V]) { m.Delete(key) }},
		{"Clear", func() *syncx.Map[K, V] { return syncx.NewMap(initial) }, func(m *syncx.Map[K, V]) { m.Clear() }},
		{"SetMissingZero", func() *syncx.Map[K, V] { return new(syncx.Map[K, V]) }, func(m *syncx.Map[K, V]) { m.Set(key, first) }},
	} {
		b.Run(tc.name, func(b *testing.B) { benchmarkMapBatches(b, tc.create, tc.run) })
	}
	b.Run("GrowFromZero", func(b *testing.B) {
		// One reported operation grows a fresh map to the target size.
		benchmarkMapBatches(b, func() *syncx.Map[K, V] { return new(syncx.Map[K, V]) }, func(m *syncx.Map[K, V]) {
			for _, key := range keys[:size] {
				m.Set(key, first)
			}
		})
	})
}

func benchmarkMapBatches[M any](b *testing.B, create func() M, run func(M)) {
	const batchSize = 32
	var fixtures [batchSize]M
	var zero M
	b.ReportAllocs()
	b.ResetTimer()
	b.StopTimer()
	for offset := 0; offset < b.N; offset += batchSize {
		count := batchSize
		if remaining := b.N - offset; remaining < count {
			count = remaining
		}
		for i := 0; i < count; i++ {
			fixtures[i] = create()
		}
		b.StartTimer()
		for _, m := range fixtures[:count] {
			run(m)
		}
		b.StopTimer()
		for i := 0; i < count; i++ {
			fixtures[i] = zero
		}
	}
}

type mapAccess[K comparable, V any] interface {
	Get(K) (V, bool)
	Set(K, V)
	Delete(K) (V, bool)
}

type mutexMap[K comparable, V any] struct {
	mu      sync.Mutex
	entries map[K]V
}

func (m *mutexMap[K, V]) Get(key K) (value V, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok = m.entries[key]
	return
}
func (m *mutexMap[K, V]) Set(key K, value V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.set(key, value)
}

// Keep the write path equivalent to Map.set, including lazy initialization.
func (m *mutexMap[K, V]) set(key K, value V) {
	if m.entries == nil {
		entries := make(map[K]V)
		entries[key] = value
		m.entries = entries
		return
	}
	m.entries[key] = value
}
func (m *mutexMap[K, V]) Delete(key K) (value V, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok = m.entries[key]
	if ok {
		delete(m.entries, key)
	}
	return
}

// A fixed typed box preserves presence independently of the stored value,
// including a nil interface. LoadAndDelete provides the same atomic removal.
type syncMapBox[V any] struct{ value V }
type typedSyncMap[K comparable, V any] struct{ entries sync.Map }

func (m *typedSyncMap[K, V]) Get(key K) (value V, ok bool) {
	stored, ok := m.entries.Load(key)
	if ok {
		value = stored.(syncMapBox[V]).value
	}
	return
}
func (m *typedSyncMap[K, V]) Set(key K, value V) { m.entries.Store(key, syncMapBox[V]{value}) }
func (m *typedSyncMap[K, V]) Delete(key K) (value V, ok bool) {
	stored, ok := m.entries.LoadAndDelete(key)
	if ok {
		value = stored.(syncMapBox[V]).value
	}
	return
}

func TestMapBenchmarkAlternatives(t *testing.T) {
	for _, tc := range []struct {
		name string
		m    mapAccess[int, any]
	}{
		{"Mutex", new(mutexMap[int, any])},
		{"RWMutex", new(syncx.Map[int, any])},
		{"SyncMap", new(typedSyncMap[int, any])},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, ok := tc.m.Get(1)
			assertMapResult[any](t, value, ok, nil, false)
			value, ok = tc.m.Delete(1)
			assertMapResult[any](t, value, ok, nil, false)
			for _, v := range []any{nil, 0, (*int)(nil), "replacement"} {
				tc.m.Set(1, v)
				value, ok = tc.m.Get(1)
				assertMapResult(t, value, ok, v, true)
			}
			value, ok = tc.m.Delete(1)
			assertMapResult[any](t, value, ok, "replacement", true)
			value, ok = tc.m.Delete(1)
			assertMapResult[any](t, value, ok, nil, false)
			tc.m.Set(1, nil)
			value, ok = tc.m.Delete(1)
			assertMapResult[any](t, value, ok, nil, true)
		})
	}
}

type mapWorkload int

const (
	mapReadHit mapWorkload = iota
	mapReadMiss
	mapWriteHot
	mapWriteShared
	mapWriteDisjoint
	mapMixedShared
	mapDeleteReinsertDisjoint
)

func benchmarkMapComparison[K comparable, V any](b *testing.B, initial map[K]V, keys []K, first, second V) {
	for _, profile := range []struct {
		name string
		kind mapWorkload
	}{
		{"ReadHitShared", mapReadHit},
		{"ReadMissShared", mapReadMiss},
		{"OverwriteHot", mapWriteHot},
		{"OverwriteShared", mapWriteShared},
		{"OverwriteDisjoint", mapWriteDisjoint},
		{"Mixed90Read10WriteShared", mapMixedShared},
		{"DeleteReinsertDisjointPair", mapDeleteReinsertDisjoint},
	} {
		b.Run(profile.name, func(b *testing.B) {
			b.Run("Mutex", func(b *testing.B) {
				m := &mutexMap[K, V]{entries: make(map[K]V, len(initial))}
				for k, v := range initial {
					m.entries[k] = v
				}
				benchmarkMapWorkload[K, V](b, m, keys, first, second, profile.kind)
			})
			b.Run("RWMutex", func(b *testing.B) {
				benchmarkMapWorkload[K, V](b, syncx.NewMap(initial), keys, first, second, profile.kind)
			})
			b.Run("SyncMap", func(b *testing.B) {
				m := new(typedSyncMap[K, V])
				for k, v := range initial {
					m.Set(k, v)
				}
				// Promote the initial entries on Go versions using the read/dirty
				// implementation, so all maps start with steady-state lookups.
				for _, k := range keys[:len(initial)] {
					m.Get(k)
				}
				benchmarkMapWorkload[K, V](b, m, keys, first, second, profile.kind)
			})
		})
	}
}

// Use -cpu=1,8. Workers and keys are prepared before timing. Each worker
// traverses the same shared key sequence or its own disjoint key partition.
// A delete/reinsert pair counts as one operation, and the mixed schedule is
// exactly 90% reads and 10% writes when b.N is divisible by ten.
func benchmarkMapWorkload[K comparable, V any](b *testing.B, m mapAccess[K, V], keys []K, first, second V, profile mapWorkload) {
	workers := runtime.GOMAXPROCS(0)
	size := len(keys) / 2
	if workers > size {
		b.Skip("more workers than initial keys")
	}
	values := [2]V{second, first}
	var ready, done sync.WaitGroup
	ready.Add(workers)
	done.Add(workers)
	start := make(chan struct{})
	for worker := 0; worker < workers; worker++ {
		go func(begin, end, lower, upper int) {
			defer done.Done()
			var result V
			ready.Done()
			<-start
			switch profile {
			case mapReadHit:
				for i := begin; i < end; i++ {
					result, _ = m.Get(keys[i%size])
				}
			case mapReadMiss:
				for i := begin; i < end; i++ {
					result, _ = m.Get(keys[size+i%size])
				}
			case mapWriteHot:
				for i := begin; i < end; i++ {
					m.Set(keys[0], values[i%2])
				}
			case mapWriteShared:
				for i := begin; i < end; i++ {
					m.Set(keys[i%size], values[(i/size)%2])
				}
			case mapWriteDisjoint:
				for i := begin; i < end; i++ {
					m.Set(keys[lower+(i-begin)%(upper-lower)], values[((i-begin)/(upper-lower))%2])
				}
			case mapMixedShared:
				for i := begin; i < end; i++ {
					if i%10 == 0 {
						m.Set(keys[(i/10)%size], values[(i/(10*size))%2])
					} else {
						result, _ = m.Get(keys[i%size])
					}
				}
			case mapDeleteReinsertDisjoint:
				for i := begin; i < end; i++ {
					key := keys[lower+(i-begin)%(upper-lower)]
					result, _ = m.Delete(key)
					m.Set(key, values[((i-begin)/(upper-lower))%2])
				}
			}
			runtime.KeepAlive(result)
		}(b.N*worker/workers, b.N*(worker+1)/workers, size*worker/workers, size*(worker+1)/workers)
	}
	ready.Wait()
	b.ReportAllocs()
	b.ResetTimer()
	close(start)
	done.Wait()
}
