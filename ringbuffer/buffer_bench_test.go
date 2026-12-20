package ringbuffer

import (
	"fmt"
	"testing"
)

// Store results outside the benchmark loop's stack so that compiler elimination
// of unused results does not hide work or slice allocations.
type benchmarkResult[T any] struct {
	value  T
	flag   bool
	number int
	slice  []T
}

var (
	intResult     benchmarkResult[int]
	pointerResult benchmarkResult[*int]
)

func BenchmarkBufferOperations(b *testing.B) {
	b.Run("Int", func(b *testing.B) { benchmarkOperations(b, 1, &intResult, newBufferForTest[int]) })
	b.Run("Pointer", func(b *testing.B) { benchmarkOperations(b, new(int), &pointerResult, newBufferForTest[*int]) })
}

func BenchmarkSyncBufferOperations(b *testing.B) {
	b.Run("Int", func(b *testing.B) { benchmarkOperations(b, 1, &intResult, newSyncBufferForTest[int]) })
	b.Run("Pointer", func(b *testing.B) { benchmarkOperations(b, new(int), &pointerResult, newSyncBufferForTest[*int]) })
}

func benchmarkOperations[T any, B bufferMethods[T]](b *testing.B, value T, result *benchmarkResult[T],
	construct func(int) (B, *Buffer[T]),
) {
	for _, capacity := range []int{1, 63, 1024} {
		b.Run(fmt.Sprintf("capacity=%d", capacity), func(b *testing.B) {
			withSpace := capacity / 2
			nonEmpty := (capacity + 1) / 2
			remove := func(buf *Buffer[T]) { buf.Pop() }
			insert := func(buf *Buffer[T]) { buf.Push(value) }
			tryPush := func(buffers []B) {
				for _, buf := range buffers {
					result.flag = buf.TryPush(value)
				}
			}
			push := func(buffers []B) {
				for _, buf := range buffers {
					result.value, result.flag = buf.Push(value)
				}
			}
			pop := func(buffers []B) {
				for _, buf := range buffers {
					result.value, result.flag = buf.Pop()
				}
			}
			peek := func(buffers []B) {
				for _, buf := range buffers {
					result.value, result.flag = buf.Peek()
				}
			}
			cases := []struct {
				name     string
				retained int
				run      func([]B)
				restore  func(*Buffer[T])
			}{
				{"TryPush/Accepted", withSpace, tryPush, remove},
				{"TryPush/Rejected", capacity, tryPush, nil},
				{"Push/WithSpace", withSpace, push, remove},
				{"Push/Overwrite", capacity, push, nil},
				{"Pop/Empty", 0, pop, nil},
				{"Pop/NonEmpty", nonEmpty, pop, insert},
				{"Peek/Empty", 0, peek, nil},
				{"Peek/NonEmpty", nonEmpty, peek, nil},
				{"Len", nonEmpty, func(buffers []B) {
					for _, buf := range buffers {
						result.number = buf.Len()
					}
				}, nil},
				{"Cap", nonEmpty, func(buffers []B) {
					for _, buf := range buffers {
						result.number = buf.Cap()
					}
				}, nil},
				{"IsEmpty", nonEmpty, func(buffers []B) {
					for _, buf := range buffers {
						result.flag = buf.IsEmpty()
					}
				}, nil},
				{"IsFull", nonEmpty, func(buffers []B) {
					for _, buf := range buffers {
						result.flag = buf.IsFull()
					}
				}, nil},
			}
			for _, tc := range cases {
				b.Run(tc.name, func(b *testing.B) {
					benchmarkBatch(b, capacity, tc.retained, 0, value, tc.run, tc.restore, construct)
				})
			}
		})
	}
}

func BenchmarkBufferAt(b *testing.B) {
	b.Run("Int", func(b *testing.B) { benchmarkAt(b, 1, &intResult, newBufferForTest[int]) })
	b.Run("Pointer", func(b *testing.B) { benchmarkAt(b, new(int), &pointerResult, newBufferForTest[*int]) })
}

func BenchmarkSyncBufferAt(b *testing.B) {
	b.Run("Int", func(b *testing.B) { benchmarkAt(b, 1, &intResult, newSyncBufferForTest[int]) })
	b.Run("Pointer", func(b *testing.B) { benchmarkAt(b, new(int), &pointerResult, newSyncBufferForTest[*int]) })
}

func benchmarkAt[T any, B bufferMethods[T]](b *testing.B, value T, result *benchmarkResult[T],
	construct func(int) (B, *Buffer[T]),
) {
	for _, tc := range []struct {
		capacity, retained int
	}{
		{1, 0},
		{1, 1},
		{63, 32},
		{1024, 0},
		{1024, 1},
		{1024, 32},
		{1024, 256},
		{1024, 1024},
		{16384, 32},
	} {
		b.Run(fmt.Sprintf("capacity=%d/retained=%d", tc.capacity, tc.retained), func(b *testing.B) {
			b.Run("layout=contiguous", func(b *testing.B) {
				benchmarkAtLayout(b, tc.capacity, tc.retained, 0, value, result, construct)
			})
			if tc.retained > 1 {
				// The oldest and middle elements lie on opposite sides of the wrap.
				head := tc.capacity - tc.retained/2
				b.Run("layout=wrapped", func(b *testing.B) {
					benchmarkAtLayout(b, tc.capacity, tc.retained, head, value, result, construct)
				})
			}
		})
	}
}

func benchmarkAtLayout[T any, B bufferMethods[T]](b *testing.B, capacity, retained, head int,
	value T, result *benchmarkResult[T], construct func(int) (B, *Buffer[T]),
) {
	run := func(name string, index int) {
		b.Run(name, func(b *testing.B) {
			benchmarkBatch(b, capacity, retained, head, value, func(buffers []B) {
				for _, buf := range buffers {
					result.value, result.flag = buf.At(index)
				}
			}, nil, construct)
		})
	}
	run("NegativeIndex", -1)
	if retained == 0 {
		run("Empty", 0)
		return
	}
	run("OutOfRange", retained)
	run("Oldest", 0)
	if retained > 1 {
		run("Middle", retained/2)
		run("Newest", retained-1)
	}
}

func BenchmarkBufferBulk(b *testing.B) {
	b.Run("Int", func(b *testing.B) { benchmarkBulk(b, 1, &intResult, newBufferForTest[int]) })
	b.Run("Pointer", func(b *testing.B) { benchmarkBulk(b, new(int), &pointerResult, newBufferForTest[*int]) })
}

func BenchmarkSyncBufferBulk(b *testing.B) {
	b.Run("Int", func(b *testing.B) { benchmarkBulk(b, 1, &intResult, newSyncBufferForTest[int]) })
	b.Run("Pointer", func(b *testing.B) { benchmarkBulk(b, new(int), &pointerResult, newSyncBufferForTest[*int]) })
}

func benchmarkBulk[T any, B bufferMethods[T]](b *testing.B, value T, result *benchmarkResult[T],
	construct func(int) (B, *Buffer[T]),
) {
	defer func() { result.slice = nil }()
	for _, tc := range []struct {
		capacity, retained int
	}{
		{63, 0},
		{63, 32},
		{1024, 0},
		{1024, 1},
		{1024, 32},
		{1024, 256},
		{1024, 1024},
		{16384, 32},
	} {
		b.Run(fmt.Sprintf("capacity=%d/retained=%d", tc.capacity, tc.retained), func(b *testing.B) {
			b.Run("layout=contiguous", func(b *testing.B) {
				benchmarkBulkLayout(b, tc.capacity, tc.retained, 0, value, result, construct)
			})
			if tc.retained > 1 {
				// Split retained elements between the end and the start of storage.
				head := tc.capacity - tc.retained/2
				b.Run("layout=wrapped", func(b *testing.B) {
					benchmarkBulkLayout(b, tc.capacity, tc.retained, head, value, result, construct)
				})
			}
		})
	}
}

func benchmarkBulkLayout[T any, B bufferMethods[T]](b *testing.B, capacity, retained, head int,
	value T, result *benchmarkResult[T], construct func(int) (B, *Buffer[T]),
) {
	var restore func(*Buffer[T])
	if retained > 0 {
		restore = func(buf *Buffer[T]) { fillBenchmarkBuffer(buf, retained, head, value) }
	}
	b.Run("Clear", func(b *testing.B) {
		benchmarkBatch(b, capacity, retained, head, value, func(buffers []B) {
			for _, buf := range buffers {
				buf.Clear()
			}
		}, restore, construct)
	})
	b.Run("Snapshot", func(b *testing.B) {
		benchmarkBatch(b, capacity, retained, head, value, func(buffers []B) {
			for _, buf := range buffers {
				result.slice = buf.Snapshot()
			}
		}, nil, construct)
	})
	b.Run("Drain", func(b *testing.B) {
		benchmarkBatch(b, capacity, retained, head, value, func(buffers []B) {
			for _, buf := range buffers {
				result.slice = buf.Drain()
			}
		}, restore, construct)
	})
}

// fillBenchmarkBuffer prepares an empty buffer at the requested head and occupancy.
// Setting the head directly keeps setup proportional to retained elements even
// for sparse wrapped buffers. This is called only outside the timed interval.
func fillBenchmarkBuffer[T any](buf *Buffer[T], retained, head int, value T) {
	buf.head = head
	for i := 0; i < retained; i++ {
		buf.Push(value)
	}
}

// benchmarkBatch measures one operation per buffer per iteration. For paths
// that change occupancy, independent buffers amortize timer overhead while
// allowing every measured invocation to start at the specified occupancy.
// State restoration and allocation of buffer storage occur outside the timer.
func benchmarkBatch[T any, B bufferMethods[T]](b *testing.B, capacity, retained, head int, value T,
	run func([]B), restore func(*Buffer[T]), construct func(int) (B, *Buffer[T]),
) {
	b.StopTimer()
	const maxBatch = 1024
	const maxSlots = 1 << 20
	batchSize := maxBatch
	if restore != nil && capacity > maxSlots/maxBatch {
		batchSize = maxSlots / capacity
		if batchSize < 1 {
			batchSize = 1
		}
	}
	if batchSize > b.N {
		batchSize = b.N
	}
	buffers := make([]B, batchSize)
	storage := make([]*Buffer[T], batchSize)
	for i := range buffers {
		if i == 0 || restore != nil {
			buf, raw := construct(capacity)
			fillBenchmarkBuffer(raw, retained, head, value)
			buffers[i], storage[i] = buf, raw
		} else {
			// Observations and operations that preserve occupancy can reuse a buffer.
			buffers[i] = buffers[0]
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.StartTimer()
	for done := 0; done < b.N; {
		count := batchSize
		if remaining := b.N - done; remaining < count {
			count = remaining
		}
		batch := buffers[:count]
		run(batch)
		done += count
		if restore != nil && done < b.N {
			b.StopTimer()
			for _, raw := range storage[:count] {
				restore(raw)
			}
			b.StartTimer()
		}
	}
	b.StopTimer()
}
