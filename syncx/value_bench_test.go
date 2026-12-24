package syncx_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/zhunkoff/go-ext/syncx"
)

// Use the same preconstructed inputs for public method and comparative
// benchmarks. The large integer case also exercises values beyond typical
// runtime interface-boxing caches.
func benchmarkCases(b *testing.B, comparative bool) {
	a, z := 1, 2
	type record struct {
		Number int
		Text   string
	}
	benchmarkCase(b, "Int32", int32(7), int32(19), comparative)
	benchmarkCase(b, "Uint64Small", uint64(1), uint64(2), comparative)
	benchmarkCase(b, "Uint64Large", uint64(1<<40), uint64(1<<41), comparative)
	benchmarkCase(b, "Pointer", &a, &z, comparative)
	benchmarkCase(b, "String", "first", "second", comparative)
	benchmarkCase(b, "Slice", []int{1, 2}, []int{3, 4}, comparative)
	benchmarkCase(b, "Map", map[string]int{"a": 1}, map[string]int{"b": 2}, comparative)
	benchmarkCase[any](b, "Interface", 42, "second", comparative)
	benchmarkCase(b, "Struct", record{1, "a"}, record{2, "b"}, comparative)
	benchmarkCase(b, "Array256", [256]byte{1}, [256]byte{2}, comparative)
	benchmarkCase(b, "Array4096", [4096]byte{1}, [4096]byte{2}, comparative)
}

func BenchmarkValueOperations(b *testing.B) {
	benchmarkCases(b, false)
}

func BenchmarkValueComparison(b *testing.B) {
	benchmarkCases(b, true)
}

func benchmarkCase[T any](b *testing.B, name string, first, second T, comparative bool) {
	b.Run(name, func(b *testing.B) {
		if comparative {
			benchmarkComparison(b, first, second)
			return
		}
		benchmarkOperations(b, first, second)
	})
}

// A global pointer sink makes construction escape as it would when the Value
// is shared. Only construction uses the sink.
var constructedValue any

func benchmarkOperations[T any](b *testing.B, first, second T) {
	b.Run("NewValue", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			constructedValue = syncx.NewValue(first)
		}
		b.StopTimer()
		constructedValue = nil
	})
	b.Run("Get", func(b *testing.B) {
		v := syncx.NewValue(first)
		var result T
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			result = v.Get()
		}
		runtime.KeepAlive(result)
	})
	b.Run("Set", func(b *testing.B) {
		v := syncx.NewValue(first)
		values := [2]T{second, first}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v.Set(values[i%2])
		}
	})
	b.Run("Swap", func(b *testing.B) {
		v := syncx.NewValue(first)
		values := [2]T{second, first}
		var result T
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			result = v.Swap(values[i%2])
		}
		runtime.KeepAlive(result)
	})
	b.Run("Update", func(b *testing.B) {
		v := syncx.NewValue(first)
		values := [2]T{second, first}
		next := 0
		update := func(T) T {
			value := values[next]
			next ^= 1
			return value
		}
		var result T
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			result = v.Update(update)
		}
		runtime.KeepAlive(result)
	})
}

// The alternatives implement the same generic Get and Set contract as Value.
// A box of fixed dynamic type allows atomic.Value to store all T, including
// nil and interfaces whose dynamic types change between writes.
type mutexValue[T any] struct {
	mu    sync.Mutex
	value T
}

func (v *mutexValue[T]) Get() T {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.value
}

func (v *mutexValue[T]) Set(value T) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.value = value
}

type atomicBox[T any] struct{ value T }

type atomicValue[T any] struct{ value atomic.Value }

func (v *atomicValue[T]) Get() T {
	stored := v.value.Load()
	if stored == nil {
		var zero T
		return zero
	}
	return stored.(atomicBox[T]).value
}

func (v *atomicValue[T]) Set(value T) {
	v.value.Store(atomicBox[T]{value: value})
}

type getSetter[T any] interface {
	Get() T
	Set(T)
}

type workload int

const (
	readOnly workload = iota
	writeOnly
	mixed
)

func benchmarkComparison[T any](b *testing.B, first, second T) {
	for _, profile := range []struct {
		name string
		kind workload
	}{
		{"ReadOnly", readOnly},
		{"WriteOnly", writeOnly},
		{"Mixed90Read10Write", mixed},
	} {
		b.Run(profile.name, func(b *testing.B) {
			b.Run("Mutex", func(b *testing.B) {
				benchmarkWorkload[T](b, &mutexValue[T]{value: first}, first, second, profile.kind)
			})
			b.Run("RWMutex", func(b *testing.B) {
				benchmarkWorkload[T](b, syncx.NewValue(first), first, second, profile.kind)
			})
			b.Run("Atomic", func(b *testing.B) {
				v := &atomicValue[T]{}
				v.Set(first)
				benchmarkWorkload[T](b, v, first, second, profile.kind)
			})
		})
	}
}

// Use -cpu=1,8 to measure one and eight workers. Each worker receives a
// disjoint contiguous part of the operation schedule, which makes the mixed
// workload exactly 90% reads and 10% writes when b.N is a multiple of ten.
// Values, worker creation and the start barrier are prepared before timing.
func benchmarkWorkload[T any](b *testing.B, v getSetter[T], first, second T, profile workload) {
	workers := runtime.GOMAXPROCS(0)
	values := [2]T{first, second}
	var ready, done sync.WaitGroup
	ready.Add(workers)
	done.Add(workers)
	start := make(chan struct{})
	for worker := 0; worker < workers; worker++ {
		go func(begin, end int) {
			defer done.Done()
			var result T
			ready.Done()
			<-start
			switch profile {
			case readOnly:
				for i := begin; i < end; i++ {
					result = v.Get()
				}
			case writeOnly:
				for i := begin; i < end; i++ {
					v.Set(values[i%2])
				}
			case mixed:
				for i := begin; i < end; i++ {
					if i%10 == 0 {
						v.Set(values[(i/10)%2])
					} else {
						result = v.Get()
					}
				}
			}
			runtime.KeepAlive(result)
		}(b.N*worker/workers, b.N*(worker+1)/workers)
	}
	ready.Wait()
	b.ReportAllocs()
	b.ResetTimer()
	close(start)
	done.Wait()
}
