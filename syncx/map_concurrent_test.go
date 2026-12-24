package syncx_test

import (
	"runtime"
	"sync"
	"testing"

	"github.com/zhunkoff/go-ext/syncx"
)

const mapWorkers = 8
const mapIterations = 256

// Start all workers from a barrier; joining them gives tests a happens-before
// edge for their per-worker results.
func runMapWorkers(run func(worker int)) {
	var ready, done sync.WaitGroup
	ready.Add(mapWorkers)
	done.Add(mapWorkers)
	start := make(chan struct{})
	for worker := 0; worker < mapWorkers; worker++ {
		go func(worker int) {
			defer done.Done()
			ready.Done()
			<-start
			run(worker)
		}(worker)
	}
	ready.Wait()
	close(start)
	done.Wait()
}

func TestMapConcurrentReadsAndWrites(t *testing.T) {
	type record struct{ First, Second, Third int }
	m := syncx.NewMapWithCapacity[int, record](mapWorkers + 1)
	for key := 0; key <= mapWorkers; key++ {
		m.Set(key, record{})
	}
	runMapWorkers(func(worker int) {
		for i := 1; i <= mapIterations; i++ {
			n := worker*mapIterations + i
			value := record{n, n, -n}
			m.Set(0, value)
			m.Set(worker+1, value)
			for key := 0; key <= mapWorkers; key++ {
				got, ok := m.Get(key)
				if !ok || got.First != got.Second || got.First != -got.Third {
					t.Errorf("incoherent value at %d: %+v, %v", key, got, ok)
					return
				}
			}
			if got, ok := m.Get(worker + 1); !ok || got != value {
				t.Errorf("own key got %+v, %v, want %+v", got, ok, value)
				return
			}
		}
	})
	assertValue(t, m.Len(), mapWorkers+1)
	for worker := 0; worker < mapWorkers; worker++ {
		n := (worker + 1) * mapIterations
		assertEntry(t, m, worker+1, record{n, n, -n}, true)
	}
}

func TestMapConcurrentSwap(t *testing.T) {
	m := syncx.NewMap(map[int]int{0: 0})
	// Each caller submits a globally unique value, so the complete exchange
	// chain can be reconstructed and checked for gaps and per-worker order.
	type exchange struct {
		old, next int
		ok        bool
	}
	var results [mapWorkers][mapIterations]exchange
	runMapWorkers(func(worker int) {
		for i := 0; i < mapIterations; i++ {
			value := worker*mapIterations + i + 1
			old, ok := m.Swap(0, value)
			results[worker][i] = exchange{old, value, ok}
		}
	})
	next := make(map[int]int, mapWorkers*mapIterations)
	for _, worker := range results {
		for _, e := range worker {
			if _, exists := next[e.old]; exists || !e.ok {
				t.Fatalf("non-atomic exchange %+v", e)
			}
			next[e.old] = e.next
		}
	}
	var positions [mapWorkers]int
	current := 0
	for i := 0; i < mapWorkers*mapIterations; i++ {
		value, ok := next[current]
		if !ok || value < 1 || value > mapWorkers*mapIterations {
			t.Fatalf("invalid chain after %d exchanges", i)
		}
		delete(next, current)
		worker, position := (value-1)/mapIterations, (value-1)%mapIterations
		if position != positions[worker] {
			t.Fatalf("worker %d exchange %d, want %d", worker, position, positions[worker])
		}
		positions[worker]++
		current = value
	}
	assertEntry(t, m, 0, current, true)
	assertValue(t, len(next), 0)
}

func TestMapConcurrentDeleteAndGetOrSet(t *testing.T) {
	m := syncx.NewMapWithCapacity[int, int](mapIterations)
	for i := 0; i < mapIterations; i++ {
		m.Set(i, i+1)
	}
	var deleted [mapWorkers][mapIterations]bool
	runMapWorkers(func(worker int) {
		for key := 0; key < mapIterations; key++ {
			value, ok := m.Delete(key)
			deleted[worker][key] = ok
			if ok && value != key+1 || !ok && value != 0 {
				t.Errorf("Delete(%d) = %d, %v", key, value, ok)
			}
		}
	})
	for key := 0; key < mapIterations; key++ {
		count := 0
		for worker := 0; worker < mapWorkers; worker++ {
			if deleted[worker][key] {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("key %d deleted %d times", key, count)
		}
	}
	assertValue(t, m.Len(), 0)
	type result struct {
		value  int
		loaded bool
	}
	var inserted [mapWorkers][mapIterations]result
	runMapWorkers(func(worker int) {
		for key := 0; key < mapIterations; key++ {
			value, loaded := m.GetOrSet(key, worker+1)
			inserted[worker][key] = result{value, loaded}
		}
	})
	for key := 0; key < mapIterations; key++ {
		winner := 0
		for worker := 0; worker < mapWorkers; worker++ {
			r := inserted[worker][key]
			if !r.loaded {
				if winner != 0 || r.value != worker+1 {
					t.Fatalf("invalid insertion at key %d: %+v", key, r)
				}
				winner = r.value
			}
		}
		if winner == 0 {
			t.Fatalf("no insertion at key %d", key)
		}
		for worker := 0; worker < mapWorkers; worker++ {
			assertValue(t, inserted[worker][key].value, winner)
		}
		assertEntry(t, m, key, winner, true)
	}
	assertValue(t, m.Len(), mapIterations)
}

func TestMapConcurrentUpdate(t *testing.T) {
	var m syncx.Map[int, int]
	var counts [mapWorkers]int
	runMapWorkers(func(worker int) {
		previous := 0
		for i := 0; i < mapIterations; i++ {
			var expected int
			got := m.Update(0, func(n int, exists bool) int {
				counts[worker]++
				if exists != (n != 0) {
					t.Errorf("counter presence inconsistent: %d, %v", n, exists)
				}
				expected = n + 1
				return expected
			})
			if got != expected {
				t.Errorf("shared Update returned %d, callback returned %d", got, expected)
			}
			if got <= previous {
				t.Errorf("shared counter result %d after %d", got, previous)
			}
			previous = got
			got = m.Update(worker+1, func(n int, exists bool) int {
				counts[worker]++
				if exists != (i != 0) || n != i {
					t.Errorf("disjoint counter: %d, %v, iteration %d", n, exists, i)
				}
				return n + 1
			})
			if got != i+1 {
				t.Errorf("disjoint result %d, want %d", got, i+1)
			}
		}
	})
	assertEntry(t, &m, 0, mapWorkers*mapIterations, true)
	for worker := 0; worker < mapWorkers; worker++ {
		assertValue(t, counts[worker], 2*mapIterations)
		assertEntry(t, &m, worker+1, mapIterations, true)
	}
	assertValue(t, m.Len(), mapWorkers+1)
}

func TestMapConcurrentConsistentViews(t *testing.T) {
	const keys = 64
	for _, tc := range []struct {
		name    string
		observe func(*testing.T, *syncx.Map[int, int]) map[int]int
	}{
		{"Snapshot", func(_ *testing.T, m *syncx.Map[int, int]) map[int]int {
			return m.Snapshot()
		}},
		{"Range", func(t *testing.T, m *syncx.Map[int, int]) map[int]int {
			view := make(map[int]int)
			m.Range(func(key, value int) bool {
				if _, ok := view[key]; ok {
					t.Errorf("duplicate key %d", key)
				}
				view[key] = value
				return true
			})
			return view
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := make(map[int]int, keys)
			for key := 0; key < keys; key++ {
				initial[key] = 0
			}
			m := syncx.NewMap(initial)
			started := make(chan struct{})
			stop := make(chan struct{})
			done := make(chan struct{})
			go func() {
				defer close(done)
				close(started)
				// Write ones in ascending key order and zeros in descending
				// order. Every real state consists of a prefix of ones
				// followed by zeros, including between individual writes.
				for {
					select {
					case <-stop:
						return
					default:
					}
					for key := 0; key < keys; key++ {
						m.Set(key, 1)
						runtime.Gosched()
					}
					for key := keys - 1; key >= 0; key-- {
						m.Set(key, 0)
						runtime.Gosched()
					}
				}
			}()
			defer func() {
				close(stop)
				<-done
			}()
			<-started
			runMapWorkers(func(_ int) {
				for i := 0; i < mapIterations; i++ {
					view := tc.observe(t, m)
					if len(view) != keys {
						t.Errorf("view contains %d entries, want %d", len(view), keys)
						return
					}
					previous := 1
					for key := 0; key < keys; key++ {
						value, ok := view[key]
						if !ok || value < 0 || value > previous {
							t.Errorf("inconsistent view at key %d: value %d, present %v, previous %d", key, value, ok, previous)
							return
						}
						previous = value
					}
					runtime.Gosched()
				}
			})
		})
	}
}

func TestMapConcurrentWholeMap(t *testing.T) {
	// The sentinel entries are all present before the first Clear and all
	// absent afterward. Entry workers only modify a disjoint, bounded key set.
	// This makes partially cleared states detectable in both observations and
	// lengths without assuming agreement between separate method calls.
	const sentinels = 64
	const mutableKeys = 4
	initial := make(map[int]int)
	for i := 0; i < sentinels; i++ {
		initial[-i-1] = -i - 1
	}
	m := syncx.NewMap(initial)
	check := func(view map[int]int) {
		count := 0
		for key, value := range view {
			if key < 0 {
				count++
				if key < -sentinels || key != value {
					t.Errorf("invalid sentinel %d:%d", key, value)
				}
			} else if key >= mutableKeys || key != value {
				t.Errorf("invalid mutable entry %d:%d", key, value)
			}
		}
		if count != 0 && count != sentinels {
			t.Errorf("observed partially cleared map (%d sentinels)", count)
		}
	}
	runMapWorkers(func(worker int) {
		for i := 0; i < mapIterations; i++ {
			switch worker {
			case 0, 1, 2, 3:
				m.Set(worker, worker)
				m.Delete(worker)
			case 4:
				m.Clear()
			case 5:
				if n := m.Len(); n < 0 || n > mutableKeys && n < sentinels || n > sentinels+mutableKeys {
					t.Errorf("invalid length %d", n)
				}
			case 6:
				check(m.Snapshot())
			case 7:
				seen := make(map[int]int)
				m.Range(func(key, value int) bool {
					if _, ok := seen[key]; ok {
						t.Errorf("duplicate key %d", key)
					}
					seen[key] = value
					return true
				})
				check(seen)
			}
		}
	})
	assertValue(t, m.Snapshot(), map[int]int{})
}
