package ringbuffer

import "testing"

// bufferMethods is shared by the internal storage, allocation, and benchmark
// tests. The external contract tests independently exercise the public API.
type bufferMethods[T any] interface {
	TryPush(T) bool
	Push(T) (T, bool)
	Pop() (T, bool)
	Peek() (T, bool)
	At(int) (T, bool)
	Len() int
	Cap() int
	IsEmpty() bool
	IsFull() bool
	Clear()
	Snapshot() []T
	Drain() []T
}

// These factories return the public buffer and its storage owner for setup
// and inspection performed without concurrent access.
func newBufferForTest[T any](capacity int) (*Buffer[T], *Buffer[T]) {
	b := New[T](capacity)
	return b, b
}

func newSyncBufferForTest[T any](capacity int) (*SyncBuffer[T], *Buffer[T]) {
	b := NewSync[T](capacity)
	return b, &b.buffer
}

func TestAdvance(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, tc := range []struct {
		index, offset, capacity, want int
	}{
		{0, 0, 1, 0},
		{0, 1, 1, 0},
		{0, 4, 5, 4},
		{4, 1, 5, 0},
		{3, 4, 5, 2},
		{3, 5, 5, 3},
		{maxInt - 2, 1, maxInt, maxInt - 1},
		{maxInt - 1, 1, maxInt, 0},
		{maxInt - 2, maxInt - 2, maxInt, maxInt - 4},
		{maxInt - 1, maxInt - 1, maxInt, maxInt - 2},
		{maxInt - 1, maxInt, maxInt, maxInt - 1},
	} {
		if got := advance(tc.index, tc.offset, tc.capacity); got != tc.want {
			t.Errorf("advance(%d, %d, %d) = %d, want %d", tc.index, tc.offset, tc.capacity, got, tc.want)
		}
	}
}

type storageElement struct {
	ref *int
	id  int
}

func TestBufferStorage(t *testing.T) {
	testBufferStorage(t, newBufferForTest[storageElement])
}

func TestSyncBufferStorage(t *testing.T) {
	testBufferStorage(t, newSyncBufferForTest[storageElement])
}

func testBufferStorage[B bufferMethods[storageElement]](t *testing.T, construct func(int) (B, *Buffer[storageElement])) {
	t.Helper()
	var zero storageElement
	values := make([]storageElement, 9)
	for i := range values {
		values[i] = storageElement{ref: new(int), id: i + 1}
	}
	b, raw := construct(5)
	storage := &raw.data[0]
	assertStorage := func(want ...storageElement) {
		t.Helper()
		if len(raw.data) != 5 || cap(raw.data) != 5 || &raw.data[0] != storage {
			t.Fatal("backing storage changed")
		}
		for i := range raw.data {
			if raw.data[i] != want[i] {
				t.Fatalf("storage[%d] = %+v, want %+v", i, raw.data[i], want[i])
			}
		}
	}
	assertStorage(zero, zero, zero, zero, zero)
	for _, value := range values[:5] {
		b.Push(value)
	}
	assertStorage(values[:5]...)
	for i := 0; i < 3; i++ {
		b.Pop()
	}
	assertStorage(zero, zero, zero, values[3], values[4])
	b.Push(values[5])
	b.TryPush(values[6])
	assertStorage(values[5], values[6], zero, values[3], values[4])
	b.TryPush(values[7])
	b.Push(values[8])
	assertStorage(values[5], values[6], values[7], values[8], values[4])
	b.Pop()
	assertStorage(values[5], values[6], values[7], values[8], zero)
	b.Pop()
	assertStorage(zero, values[6], values[7], values[8], zero)
	b.Push(values[0])
	b.Push(values[1])
	b.Pop()
	assertStorage(values[1], zero, values[7], values[8], values[0])
	b.Clear()
	assertStorage(zero, zero, zero, zero, zero)
	for _, value := range values[:5] {
		b.Push(value)
	}
	b.Pop()
	b.Pop()
	b.Push(values[5])
	assertStorage(values[5], zero, values[2], values[3], values[4])
	b.Drain()
	assertStorage(zero, zero, zero, zero, zero)
	if b.Len() != 0 || b.Cap() != 5 {
		t.Fatalf("after Drain: length = %d, capacity = %d", b.Len(), b.Cap())
	}
}

func TestBufferStorageReleaseBoundaries(t *testing.T) {
	testBufferStorageReleaseBoundaries(t, newBufferForTest[*int])
}

func TestSyncBufferStorageReleaseBoundaries(t *testing.T) {
	testBufferStorageReleaseBoundaries(t, newSyncBufferForTest[*int])
}

func testBufferStorageReleaseBoundaries[B bufferMethods[*int]](t *testing.T, construct func(int) (B, *Buffer[*int])) {
	t.Helper()
	for _, layout := range []struct {
		name           string
		capacity, head int
	}{
		{"CapacityOne", 1, 0},
		{"HeadAtStart", 5, 0},
		{"HeadAtEnd", 5, 4},
	} {
		t.Run(layout.name, func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				retained int
				remove   func(B)
			}{
				{"PopLast", 1, func(b B) { b.Pop() }},
				{"ClearFull", layout.capacity, func(b B) { b.Clear() }},
				{"DrainFull", layout.capacity, func(b B) { b.Drain() }},
			} {
				t.Run(tc.name, func(t *testing.T) {
					b, raw := construct(layout.capacity)
					storage := &raw.data[0]
					// Fill and overwrite to position the head in a full buffer.
					// For PopLast, fill through the target slot and pop its predecessors.
					for i := 0; i < layout.head+tc.retained; i++ {
						b.Push(new(int))
					}
					if tc.retained < layout.capacity {
						for i := 0; i < layout.head; i++ {
							b.Pop()
						}
					}
					if b.Len() != tc.retained || raw.head != layout.head {
						t.Fatalf("initial length = %d, head = %d; want %d, %d", b.Len(), raw.head, tc.retained, layout.head)
					}
					for i := 0; i < tc.retained; i++ {
						index := (layout.head + i) % layout.capacity
						if raw.data[index] == nil {
							t.Fatalf("initial storage[%d] is unexpectedly nil", index)
						}
					}

					tc.remove(b)

					if b.Len() != 0 || !b.IsEmpty() || b.Cap() != layout.capacity ||
						cap(raw.data) != layout.capacity || &raw.data[0] != storage {
						t.Fatal("buffer is not empty or its backing storage changed")
					}
					for i, value := range raw.data {
						if value != nil {
							t.Errorf("storage[%d] retains a removed reference", i)
						}
					}
				})
			}
		})
	}
}

var allocationSlice []int

func TestBufferAllocations(t *testing.T) {
	testBufferAllocations(t, New[int](3), new(Buffer[int]))
}

func TestSyncBufferAllocations(t *testing.T) {
	testBufferAllocations(t, NewSync[int](3), new(SyncBuffer[int]))
}

func testBufferAllocations[B bufferMethods[int]](t *testing.T, b, zero B) {
	t.Helper()
	defer func() { allocationSlice = nil }()
	assertAllocs := func(name string, want float64, operation func()) {
		t.Helper()
		if got := testing.AllocsPerRun(100, operation); got != want {
			t.Errorf("%s: %g allocations per run, want %g", name, got, want)
		}
	}
	assertAtAllocs := func(name string, buf B, index int) {
		assertAllocs(name, 0, func() { intResult.value, intResult.flag = buf.At(index) })
	}
	assertAtAllocs("At zero buffer", zero, 0)
	assertAtAllocs("At empty buffer", b, 0)
	assertAllocs("zero buffer", 0, func() {
		zero.TryPush(1)
		zero.Pop()
		zero.Peek()
		zero.Len()
		zero.Cap()
		zero.IsEmpty()
		zero.IsFull()
		zero.Clear()
		allocationSlice = zero.Snapshot()
		allocationSlice = zero.Drain()
	})
	assertAllocs("empty operations", 0, func() {
		b.Pop()
		b.Peek()
		b.Clear()
		allocationSlice = b.Snapshot()
		allocationSlice = b.Drain()
	})
	assertAllocs("TryPush and Pop", 0, func() {
		b.TryPush(1)
		b.Pop()
	})
	assertAllocs("Push with space and Pop", 0, func() {
		b.Push(1)
		b.Pop()
	})
	b.Clear() // Reset the head after the preceding insertion and removal loops.
	for i := 0; i < b.Cap(); i++ {
		b.Push(i)
	}
	assertAtAllocs("At contiguous", b, 1)
	assertAtAllocs("At negative index", b, -1)
	assertAtAllocs("At index equal to length", b, b.Len())
	b.Push(1) // Move the head so retained elements cross the storage boundary.
	assertAtAllocs("At wrapped before boundary", b, 0)
	assertAtAllocs("At wrapped after boundary", b, b.Len()-1)
	assertAtAllocs("At wrapped negative index", b, -1)
	assertAtAllocs("At wrapped index equal to length", b, b.Len())
	assertAllocs("full operations", 0, func() {
		b.TryPush(1)
		b.Push(1)
		b.Peek()
		b.Len()
		b.Cap()
		b.IsEmpty()
		b.IsFull()
	})
	assertAllocs("nonempty Snapshot", 1, func() { allocationSlice = b.Snapshot() })
	b.Clear()
	assertAllocs("nonempty Clear", 0, func() {
		b.TryPush(1)
		b.TryPush(2)
		b.Clear()
	})
	assertAllocs("nonempty Drain", 1, func() {
		b.TryPush(1)
		b.TryPush(2)
		allocationSlice = b.Drain()
	})
}
