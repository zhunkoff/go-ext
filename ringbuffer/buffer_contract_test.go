package ringbuffer_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/zhunkoff/go-ext/ringbuffer"
)

// bufferContract describes the public operations shared by Buffer and SyncBuffer.
type bufferContract[T any] interface {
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

func TestBufferContract(t *testing.T) {
	t.Run("Int", func(t *testing.T) {
		testBufferContract(t,
			func(capacity int) bufferContract[int] { return ringbuffer.New[int](capacity) },
			func() bufferContract[int] { return new(ringbuffer.Buffer[int]) },
			func(value int) int { return value },
		)
	})
	t.Run("Pointer", func(t *testing.T) {
		testBufferContract(t,
			func(capacity int) bufferContract[*int] { return ringbuffer.New[*int](capacity) },
			func() bufferContract[*int] { return new(ringbuffer.Buffer[*int]) },
			func(value int) *int { return &value },
		)
	})
}

func TestSyncBufferContract(t *testing.T) {
	t.Run("Int", func(t *testing.T) {
		testBufferContract(t,
			func(capacity int) bufferContract[int] { return ringbuffer.NewSync[int](capacity) },
			func() bufferContract[int] { return new(ringbuffer.SyncBuffer[int]) },
			func(value int) int { return value },
		)
	})
	t.Run("Pointer", func(t *testing.T) {
		testBufferContract(t,
			func(capacity int) bufferContract[*int] { return ringbuffer.NewSync[*int](capacity) },
			func() bufferContract[*int] { return new(ringbuffer.SyncBuffer[*int]) },
			func(value int) *int { return &value },
		)
	})
}

func testBufferContract[T comparable](t *testing.T, construct func(int) bufferContract[T],
	zeroBuffer func() bufferContract[T], element func(int) T,
) {
	var zero T
	t.Run("InvalidCapacity", func(t *testing.T) {
		for _, capacity := range []int{0, -1, -10} {
			t.Run(fmt.Sprint(capacity), func(t *testing.T) {
				requirePanic(t, func() { construct(capacity) })
			})
		}
	})

	t.Run("ZeroValue", func(t *testing.T) {
		b := zeroBuffer()
		for i := 0; i < 2; i++ {
			requireCompletion(t, "zero-value buffer before Push", func() error {
				if err := checkState(b, 0, nil); err != nil {
					return err
				}
				if b.TryPush(element(1)) {
					return fmt.Errorf("TryPush succeeded on a zero-capacity buffer")
				}
				return checkState(b, 0, nil)
			})
			requireCompletion(t, "zero-capacity Push", func() error {
				if !didPanic(func() { b.Push(element(2)) }) {
					return fmt.Errorf("expected panic")
				}
				return nil
			})
			requireCompletion(t, "zero-value buffer after recovered Push panic", func() error {
				if err := checkState(b, 0, nil); err != nil {
					return err
				}
				got, ok := b.Pop()
				if err := checkOutcome("Pop", got, ok, zero, false); err != nil {
					return err
				}
				b.Clear()
				if err := checkContents(b.Drain(), nil); err != nil {
					return err
				}
				return checkState(b, 0, nil)
			})
		}
	})

	for _, capacity := range []int{1, 3, 5, 8} {
		t.Run(fmt.Sprintf("FIFO/capacity=%d", capacity), func(t *testing.T) {
			b := construct(capacity)
			for cycle := 0; cycle < 3; cycle++ {
				assertState(t, b, capacity, nil)
				got, ok := b.Pop()
				assertOutcome(t, "Pop", got, ok, zero, false)
				var want []T
				for i := 0; i < capacity; i++ {
					value := element(i + 1)
					if (cycle+i)%2 == 0 {
						if !b.TryPush(value) {
							t.Fatal("TryPush rejected a value with space available")
						}
					} else {
						got, overwritten := b.Push(value)
						assertOutcome(t, "Push", got, overwritten, zero, false)
					}
					want = append(want, value)
					assertState(t, b, capacity, want)
				}

				for i := 0; i < 3*capacity+1; i++ {
					if b.TryPush(zero) {
						t.Fatal("TryPush accepted a value in a full buffer")
					}
					assertState(t, b, capacity, want)
					value := element(100 + i)
					got, overwritten := b.Push(value)
					assertOutcome(t, "Push", got, overwritten, want[0], true)
					want = append(want[1:], value)
					assertState(t, b, capacity, want)
				}

				// Alternate removals and insertions to wrap the front and back.
				for i := 0; i < 2*capacity+1; i++ {
					got, ok := b.Pop()
					assertOutcome(t, "Pop", got, ok, want[0], true)
					want = want[1:]
					assertState(t, b, capacity, want)
					value := element(200 + i)
					if i%2 == 0 {
						if !b.TryPush(value) {
							t.Fatal("TryPush rejected a value after Pop")
						}
					} else {
						got, overwritten := b.Push(value)
						assertOutcome(t, "Push", got, overwritten, zero, false)
					}
					want = append(want, value)
					assertState(t, b, capacity, want)
				}
				for len(want) > 0 {
					got, ok := b.Pop()
					assertOutcome(t, "Pop", got, ok, want[0], true)
					want = want[1:]
					assertState(t, b, capacity, want)
				}
				got, ok = b.Pop()
				assertOutcome(t, "Pop", got, ok, zero, false)
			}
		})
	}

	t.Run("ZeroElement", func(t *testing.T) {
		b := construct(1)
		if !b.TryPush(zero) {
			t.Fatal("TryPush rejected the zero element")
		}
		assertState(t, b, 1, []T{zero})
		got, ok := b.Pop()
		assertOutcome(t, "Pop", got, ok, zero, true)
		assertState(t, b, 1, nil)
		got, ok = b.Push(zero)
		assertOutcome(t, "Push", got, ok, zero, false)
		assertState(t, b, 1, []T{zero})
		value := element(1)
		got, ok = b.Push(value)
		assertOutcome(t, "Push", got, ok, zero, true)
		assertState(t, b, 1, []T{value})
		got, ok = b.Push(zero)
		assertOutcome(t, "Push", got, ok, value, true)
		assertContents(t, b.Drain(), []T{zero})
		assertState(t, b, 1, nil)
	})

	t.Run("BulkOperations", func(t *testing.T) {
		for _, size := range []int{0, 1, 4, 5} {
			t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
				const capacity = 5
				b := construct(capacity)
				for round := 0; round < 2; round++ {
					// Advance the head, then fill to the requested occupancy.
					for i := 0; i < 3; i++ {
						b.Push(element(i + 1))
						b.Pop()
					}
					var want []T
					for i := 0; i < size; i++ {
						value := element(10 + i)
						b.Push(value)
						want = append(want, value)
					}
					assertState(t, b, capacity, want)
					if round == 0 {
						b.Clear()
					} else {
						assertContents(t, b.Drain(), want)
					}
					assertState(t, b, capacity, nil)
					assertContents(t, b.Drain(), nil)
				}
				value := element(99)
				if !b.TryPush(value) {
					t.Fatal("TryPush failed after Clear and Drain")
				}
				assertState(t, b, capacity, []T{value})
			})
		}
	})

	t.Run("SliceOwnership", func(t *testing.T) {
		b := construct(3)
		first, second, third := element(1), element(2), element(3)
		b.Push(element(9))
		b.Push(first)
		b.Push(second)
		b.Push(third)
		want := []T{first, second, third}
		snapshot := b.Snapshot()
		other := b.Snapshot()
		assertContents(t, snapshot, want)
		snapshot[0] = zero
		assertContents(t, other, want)
		assertState(t, b, 3, want)
		drained := b.Drain()
		assertContents(t, drained, want)
		assertState(t, b, 3, nil)
		drained[1] = zero
		assertContents(t, snapshot, []T{zero, second, third})
		assertContents(t, other, want)
		for i := 0; i < 5; i++ {
			b.Push(element(10 + i))
		}
		b.Pop()
		b.Clear()
		assertContents(t, drained, []T{first, zero, third})
		assertContents(t, snapshot, []T{zero, second, third})
		assertContents(t, other, want)
	})
}

func assertState[T comparable](t *testing.T, b bufferContract[T], capacity int, want []T) {
	t.Helper()
	if err := checkState(b, capacity, want); err != nil {
		t.Fatal(err)
	}
}

func checkState[T comparable](b bufferContract[T], capacity int, want []T) error {
	if got := b.Cap(); got != capacity {
		return fmt.Errorf("Cap() = %d, want %d", got, capacity)
	}
	if got := b.Len(); got != len(want) {
		return fmt.Errorf("Len() = %d, want %d", got, len(want))
	}
	if got := b.IsEmpty(); got != (len(want) == 0) {
		return fmt.Errorf("IsEmpty() = %t with length %d", got, len(want))
	}
	if got := b.IsFull(); got != (len(want) == capacity) {
		return fmt.Errorf("IsFull() = %t with length %d and capacity %d", got, len(want), capacity)
	}
	var first T
	if len(want) > 0 {
		first = want[0]
	}
	got, ok := b.Peek()
	if err := checkOutcome("Peek", got, ok, first, len(want) > 0); err != nil {
		return err
	}
	if err := checkContents(b.Snapshot(), want); err != nil {
		return err
	}
	checkAt := func(index int, value T, wantOK bool) error {
		got, ok := b.At(index)
		if err := checkOutcome(fmt.Sprintf("At(%d)", index), got, ok, value, wantOK); err != nil {
			return err
		}
		if length, actualCapacity := b.Len(), b.Cap(); length != len(want) || actualCapacity != capacity {
			return fmt.Errorf("At(%d) changed length or capacity: got %d/%d, want %d/%d", index, length, actualCapacity, len(want), capacity)
		}
		if err := checkContents(b.Snapshot(), want); err != nil {
			return fmt.Errorf("At(%d) changed contents: %w", index, err)
		}
		return nil
	}
	for index, value := range want {
		if err := checkAt(index, value, true); err != nil {
			return err
		}
	}
	var zero T
	maxInt := int(^uint(0) >> 1)
	for _, index := range []int{-maxInt - 1, -1, len(want), len(want) + 1, capacity, maxInt} {
		if err := checkAt(index, zero, false); err != nil {
			return err
		}
	}
	return nil
}

func assertOutcome[T comparable](t *testing.T, operation string, got T, ok bool, want T, wantOK bool) {
	t.Helper()
	if err := checkOutcome(operation, got, ok, want, wantOK); err != nil {
		t.Fatal(err)
	}
}

func checkOutcome[T comparable](operation string, got T, ok bool, want T, wantOK bool) error {
	if got != want || ok != wantOK {
		return fmt.Errorf("%s returned (%v, %t), want (%v, %t)", operation, got, ok, want, wantOK)
	}
	return nil
}

func assertContents[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if err := checkContents(got, want); err != nil {
		t.Fatal(err)
	}
}

func checkContents[T comparable](got, want []T) error {
	if len(got) != len(want) || (len(want) == 0 && got != nil) {
		return fmt.Errorf("contents = %#v, want %#v (nil when empty)", got, want)
	}
	for i, value := range want {
		if got[i] != value {
			return fmt.Errorf("contents[%d] = %v, want %v", i, got[i], value)
		}
	}
	return nil
}

func requirePanic(t *testing.T, call func()) {
	t.Helper()
	if !didPanic(call) {
		t.Fatal("expected panic")
	}
}

func didPanic(call func()) (panicked bool) {
	panicked = true
	defer func() {
		// Go 1.18 permits a nil return from recover after panic(nil).
		_ = recover()
	}()
	call()
	return false
}

// Run potentially blocking buffer operations outside the test goroutine.
// Checks return errors so that a timed-out worker never calls testing.T.
func requireCompletion(t *testing.T, description string, check func() error) {
	t.Helper()
	const timeout = 10 * time.Second
	result := make(chan error, 1)
	go func() { result <- check() }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("%s: %v", description, err)
		}
	case <-timer.C:
		t.Fatalf("%s did not complete within %s", description, timeout)
	}
}

type referenceValue struct {
	label  int
	values []int
	ref    *int
}

func TestBufferReferenceElements(t *testing.T) {
	testReferenceElements(t, func(capacity int) bufferContract[referenceValue] {
		return ringbuffer.New[referenceValue](capacity)
	})
}

func TestSyncBufferReferenceElements(t *testing.T) {
	testReferenceElements(t, func(capacity int) bufferContract[referenceValue] {
		return ringbuffer.NewSync[referenceValue](capacity)
	})
}

func testReferenceElements(t *testing.T, construct func(int) bufferContract[referenceValue]) {
	t.Helper()
	value := referenceValue{label: 1, values: []int{2}, ref: new(int)}
	b := construct(1)
	if !b.TryPush(value) {
		t.Fatal("TryPush rejected the reference-containing value")
	}
	value.label = 3
	value.values[0] = 4
	*value.ref = 5
	assertValue := func(got referenceValue, ok bool) {
		t.Helper()
		if !ok || got.label != 1 || got.ref != value.ref || *got.ref != 5 ||
			len(got.values) != 1 || &got.values[0] != &value.values[0] || got.values[0] != 4 {
			t.Fatalf("element = %+v, ok = %t; want copied fields and shared references", got, ok)
		}
	}
	peeked, ok := b.Peek()
	assertValue(peeked, ok)
	peeked.label = 6
	indexed, ok := b.At(0)
	assertValue(indexed, ok)
	indexed.label = 8
	snapshot := b.Snapshot()
	if len(snapshot) != 1 {
		t.Fatalf("Snapshot length = %d, want 1", len(snapshot))
	}
	assertValue(snapshot[0], true)
	snapshot[0].label = 7
	assertValue(b.Pop())

	value.label = 1
	b.Push(value)
	assertValue(b.Push(referenceValue{}))
	if !b.IsFull() {
		t.Fatal("Push changed the full buffer length")
	}
	b.Push(value)
	drained := b.Drain()
	if len(drained) != 1 {
		t.Fatalf("Drain length = %d, want 1", len(drained))
	}
	assertValue(drained[0], true)
	drained[0].values[0] = 8
	if value.values[0] != 8 || snapshot[0].values[0] != 8 || snapshot[0].label != 7 {
		t.Fatal("copied element values did not preserve ordinary assignment semantics")
	}
}

func ExampleBuffer() {
	b := ringbuffer.New[int](2)
	fmt.Println(b.TryPush(10))
	fmt.Println(b.TryPush(20))
	fmt.Println(b.TryPush(30))
	fmt.Println(b.Push(30))
	fmt.Println(b.At(1))
	fmt.Println(b.Pop())
	fmt.Println(b.Drain())
	// Output:
	// true
	// true
	// false
	// 10 true
	// 30 true
	// 20 true
	// [30]
}

func ExampleSyncBuffer() {
	b := ringbuffer.NewSync[int](2)
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.TryPush(10)
		b.TryPush(20)
	}()
	<-done
	fmt.Println(b.At(1))
	fmt.Println(b.Pop())
	fmt.Println(b.Drain())
	// Output:
	// 20 true
	// 10 true
	// [20]
}
