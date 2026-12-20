package ringbuffer

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

// mutexBenchmarkBuffer is the alternative synchronization strategy for the
// contention comparison. Like SyncBuffer, it delegates to a private Buffer.
type mutexBenchmarkBuffer[T any] struct {
	mu     sync.Mutex
	buffer Buffer[T]
}

func (b *mutexBenchmarkBuffer[T]) Push(value T) (T, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Push(value)
}

func (b *mutexBenchmarkBuffer[T]) Pop() (T, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Pop()
}

func (b *mutexBenchmarkBuffer[T]) Peek() (T, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Peek()
}

func (b *mutexBenchmarkBuffer[T]) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Len()
}

func (b *mutexBenchmarkBuffer[T]) Snapshot() []T {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Snapshot()
}

type contentionBuffer interface {
	Push(int) (int, bool)
	Pop() (int, bool)
	Peek() (int, bool)
	Len() int
	Snapshot() []int
}

type contentionOperation uint8

const (
	contentionPush contentionOperation = iota
	contentionPop
	contentionPeek
	contentionLen
	contentionSnapshot
)

// contentionSchedule spreads the specified number of mutations over a
// twenty-operation cycle. Mutations alternate between Push and Pop; reads
// alternate between Peek and Len, with periodic Snapshot calls when requested.
func contentionSchedule(mutations int, snapshots bool) [20]contentionOperation {
	var schedule [20]contentionOperation
	writes, reads := 0, 0
	for i := range schedule {
		if (i+1)*mutations/len(schedule) != i*mutations/len(schedule) {
			if writes%2 == 0 {
				schedule[i] = contentionPush
			} else {
				schedule[i] = contentionPop
			}
			writes++
		} else {
			if snapshots && reads%5 == 0 {
				schedule[i] = contentionSnapshot
			} else if reads%2 == 0 {
				schedule[i] = contentionPeek
			} else {
				schedule[i] = contentionLen
			}
			reads++
		}
	}
	return schedule
}

func BenchmarkSyncBufferContention(b *testing.B) {
	const capacity = 63
	for _, profile := range []struct {
		name      string
		mutations int
		snapshots bool
	}{
		{"MutationHeavy", 18, false},
		{"Mixed", 10, false},
		{"ReadHeavy", 2, false},
		{"ReadHeavySnapshots", 2, true},
	} {
		b.Run(profile.name, func(b *testing.B) {
			schedule := contentionSchedule(profile.mutations, profile.snapshots)
			b.Run("Mutex", func(b *testing.B) {
				buffer := &mutexBenchmarkBuffer[int]{buffer: newBuffer[int](capacity)}
				benchmarkContention(b, buffer, schedule)
			})
			b.Run("RWMutex", func(b *testing.B) {
				benchmarkContention(b, NewSync[int](capacity), schedule)
			})
		})
	}
}

func benchmarkContention(b *testing.B, buffer contentionBuffer, schedule [20]contentionOperation) {
	for i := 0; i < 32; i++ {
		buffer.Push(i)
	}
	var workers uint32
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		// Stagger worker schedules to avoid artificially synchronized writes.
		index := int(atomic.AddUint32(&workers, 1) % uint32(len(schedule)))
		var result benchmarkResult[int]
		for pb.Next() {
			switch schedule[index] {
			case contentionPush:
				result.value, result.flag = buffer.Push(index)
			case contentionPop:
				result.value, result.flag = buffer.Pop()
			case contentionPeek:
				result.value, result.flag = buffer.Peek()
			case contentionLen:
				result.number = buffer.Len()
			case contentionSnapshot:
				result.slice = buffer.Snapshot()
			}
			index++
			if index == len(schedule) {
				index = 0
			}
		}
		runtime.KeepAlive(result)
	})
}
