package ringbuffer_test

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zhunkoff/go-ext/ringbuffer"
)

func TestSyncBufferConcurrentTryPushPop(t *testing.T) {
	for _, capacity := range []int{1, 31} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) { testMPMC(t, capacity, false) })
	}
}

func TestSyncBufferConcurrentPushPop(t *testing.T) {
	for _, capacity := range []int{1, 31} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) { testMPMC(t, capacity, true) })
	}
}

// Every producer inserts unique values. In rejection mode it retries until
// accepted. In overwrite mode, an evicted value must be accounted for along
// with the values removed by consumers. Either way every value must be
// retrieved exactly once and the buffer must end empty.
func testMPMC(t *testing.T, capacity int, overwrite bool) {
	t.Helper()
	const producerCount, consumerCount, perProducer = 4, 4, 500
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	b := ringbuffer.NewSync[int](capacity)
	var producers, consumers sync.WaitGroup
	var evicted [producerCount][]int
	var received [consumerCount][]int
	start := make(chan struct{})
	producersDone := make(chan struct{})
	for i := 0; i < producerCount; i++ {
		producers.Add(1)
		go func(producer int) {
			defer producers.Done()
			<-start
			for i := 0; i < perProducer && ctx.Err() == nil; i++ {
				value := producer*perProducer + i
				if overwrite {
					if old, ok := b.Push(value); ok {
						evicted[producer] = append(evicted[producer], old)
					}
				} else {
					for ctx.Err() == nil && !b.TryPush(value) {
						runtime.Gosched()
					}
				}
			}
		}(i)
	}
	for i := 0; i < consumerCount; i++ {
		consumers.Add(1)
		go func(consumer int) {
			defer consumers.Done()
			<-start
			finished := false
			for ctx.Err() == nil {
				// Check producer completion before Pop so an empty result can
				// only end consumption once no more insertions are possible.
				select {
				case <-producersDone:
					finished = true
				default:
				}
				if value, ok := b.Pop(); ok {
					received[consumer] = append(received[consumer], value)
				} else if finished {
					return
				} else {
					runtime.Gosched()
				}
			}
		}(i)
	}
	done := make(chan struct{})
	go func() {
		producers.Wait()
		close(producersDone)
		consumers.Wait()
		close(done)
	}()
	close(start)
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("concurrent producers or consumers did not complete")
	}

	var counts [producerCount * perProducer]int
	countValues := func(values []int) {
		t.Helper()
		for _, value := range values {
			if value < 0 || value >= len(counts) {
				t.Errorf("unexpected retrieved value %d", value)
				continue
			}
			counts[value]++
		}
	}
	for _, values := range evicted {
		countValues(values)
	}
	for _, values := range received {
		countValues(values)
	}
	for value, count := range counts {
		if count != 1 {
			t.Errorf("value %d retrieved %d times, want exactly once", value, count)
		}
	}
	assertState[int](t, b, capacity, nil)
}

func TestSyncBufferConcurrentSnapshotDrain(t *testing.T) {
	const capacity, total = 31, 4000
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	b := ringbuffer.NewSync[int](capacity)
	producerDone := make(chan struct{})
	go func() {
		defer close(producerDone)
		for i := 1; i <= total && ctx.Err() == nil; i++ {
			for ctx.Err() == nil && !b.TryPush(i) {
				runtime.Gosched()
			}
		}
	}()
	result := make(chan error, 1)
	go func() {
		want := 1
		for want <= total && ctx.Err() == nil {
			snapshot := b.Snapshot()
			drained := b.Drain()
			// With one remover and an append-only producer, the snapshot must
			// be a prefix of the following drain. Each drain must continue
			// the exact FIFO sequence retrieved by preceding drains.
			if len(snapshot) > len(drained) || len(drained) > capacity {
				result <- fmt.Errorf("snapshot %v, drain %v, capacity %d", snapshot, drained, capacity)
				return
			}
			for i, value := range snapshot {
				if value != drained[i] {
					result <- fmt.Errorf("snapshot %v is not a prefix of drain %v", snapshot, drained)
					return
				}
			}
			for _, value := range drained {
				if value != want || want > total {
					result <- fmt.Errorf("drained %d, want %d", value, want)
					return
				}
				want++
			}
			if len(drained) == 0 {
				runtime.Gosched()
			}
		}
		result <- ctx.Err()
	}()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("concurrent snapshots and drains did not complete")
	}
	select {
	case <-producerDone:
	case <-ctx.Done():
		t.Fatal("producer did not complete")
	}
	assertState[int](t, b, capacity, nil)
}

func TestSyncBufferConcurrentClear(t *testing.T) {
	const beforeClear, total = 8, 16
	const capacity = total + 2 // The history must not overwrite any elements.
	initial := make([]int, beforeClear)
	for i := range initial {
		initial[i] = i + 1
	}
	producer := make([]historyOperation, total-beforeClear)
	for i := range producer {
		producer[i] = historyOperation{"Push", beforeClear + i + 1}
	}
	consumer := make([]historyOperation, beforeClear)
	for i := range consumer {
		consumer[i] = historyOperation{"Pop", 0}
	}
	// Start Clear, insertions, removals and observations together. Record
	// every call, including unsuccessful pops and an insertion after Clear
	// returns. A final insertion after all workers finish must be retained.
	workers := [][]historyOperation{
		{{"Clear", 0}, {"Push", total + 1}},
		producer,
		consumer,
		{{"Snapshot", 0}, {"Peek", 0}, {"Len", 0}},
	}
	for round := 0; round < 60; round++ {
		checkConcurrentHistory(t, round, capacity, initial, workers, historyOperation{"Push", total + 2})
	}
}

// A history records invocation and response events, so each observed operation
// must fit a sequential FIFO execution that respects non-overlapping calls.
// Short histories permit an exhaustive search, including operations returning
// observations, and distinguish permitted interleavings from partial updates.
type historyOperation struct {
	name  string
	value int
}

type historyResult struct {
	value    int
	ok       bool
	contents []int
}

type historyCall struct {
	operation     historyOperation
	start, finish uint64
	result        historyResult
}

func TestFIFOHistoryClearAtomicity(t *testing.T) {
	initial := []int{1, 2}
	// An overlapping Pop can remove the first value before Clear or find the
	// buffer empty after Clear. Returning the second value is impossible.
	for _, tc := range []struct {
		name  string
		value int
		ok    bool
		valid bool
	}{
		{"PopBeforeClear", 1, true, true},
		{"PopAfterClear", 0, false, true},
		{"PopDuringPartialClear", 2, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := []historyCall{
				{operation: historyOperation{"Clear", 0}, start: 1, finish: 4},
				{operation: historyOperation{"Pop", 0}, start: 2, finish: 3, result: historyResult{value: tc.value, ok: tc.ok}},
			}
			if got := matchesFIFOHistory(3, initial, nil, calls); got != tc.valid {
				t.Fatalf("history validity = %t, want %t", got, tc.valid)
			}
		})
	}
	t.Run("PushAfterClear", func(t *testing.T) {
		calls := []historyCall{
			{operation: historyOperation{"Clear", 0}, start: 1, finish: 2},
			{operation: historyOperation{"Push", 3}, start: 3, finish: 4},
		}
		if !matchesFIFOHistory(3, initial, []int{3}, calls) {
			t.Fatal("history rejected an element retained after Clear")
		}
		if matchesFIFOHistory(3, initial, nil, calls) {
			t.Fatal("history accepted loss of an element inserted after Clear")
		}
	})
}

func TestFIFOHistoryAtAtomicity(t *testing.T) {
	// An overlapping At(1) can observe the middle element either before or
	// after a full-buffer Push. Both observations must preserve the queue.
	for _, tc := range []struct {
		name  string
		value int
		ok    bool
		valid bool
	}{
		{"AtBeforePush", 2, true, true},
		{"AtAfterPush", 3, true, true},
		{"AtWrongIndex", 4, true, false},
		{"AtMissingElement", 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := []historyCall{
				{operation: historyOperation{"Push", 4}, start: 1, finish: 4, result: historyResult{value: 1, ok: true}},
				{operation: historyOperation{"At", 1}, start: 2, finish: 3, result: historyResult{value: tc.value, ok: tc.ok}},
			}
			if got := matchesFIFOHistory(3, []int{1, 2, 3}, []int{2, 3, 4}, calls); got != tc.valid {
				t.Fatalf("history validity = %t, want %t", got, tc.valid)
			}
		})
	}
}

func TestSyncBufferConcurrentHistory(t *testing.T) {
	for _, capacity := range []int{1, 3, 7} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			for round := 0; round < 60; round++ {
				var initial []int
				for i := 0; i < round%(capacity+1); i++ {
					initial = append(initial, i+1)
				}
				// Workers insert and remove unique values, observe the state,
				// and insert again after Clear and Drain have returned.
				workers := [][]historyOperation{
					{{"Push", 11}, {"Pop", 0}, {"Push", 12}, {"TryPush", 13}},
					{{"Push", 21}, {"Pop", 0}, {"TryPush", 22}, {"Peek", 0}},
					{{"Clear", 0}, {"Push", 31}, {"Drain", 0}, {"Push", 32}},
					{{"Snapshot", 0}, {"Len", 0}, {"IsEmpty", 0}, {"IsFull", 0}, {"Cap", 0}, {"Snapshot", 0}},
				}
				checkConcurrentHistory(t, round, capacity, initial, workers)
			}
		})
	}
}

func TestSyncBufferConcurrentAt(t *testing.T) {
	for _, capacity := range []int{1, 3, 7} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			for round := 0; round < 60; round++ {
				initial := make([]int, round%(capacity+1))
				for i := range initial {
					initial[i] = i + 1
				}
				workers := [][]historyOperation{
					{{"Push", 11}, {"Push", 12}, {"TryPush", 13}},
					{{"Pop", 0}, {"Push", 21}, {"Pop", 0}},
					{{"At", 0}, {"At", capacity / 2}, {"At", capacity - 1}},
					{{"At", -1}, {"At", 1}, {"At", capacity}},
				}
				checkConcurrentHistory(t, round, capacity, initial, workers)
			}
		})
	}
}

// Run a complete history within the timeout, including initial insertions,
// concurrent calls, subsequent operations, and the final observation.
func checkConcurrentHistory(t *testing.T, round, capacity int, initial []int,
	workers [][]historyOperation, after ...historyOperation,
) {
	t.Helper()
	requireCompletion(t, fmt.Sprintf("concurrent FIFO history (capacity %d, round %d)", capacity, round), func() error {
		b := ringbuffer.NewSync[int](capacity)
		for _, value := range initial {
			b.Push(value)
		}
		var clock uint64
		var wg sync.WaitGroup
		start := make(chan struct{})
		histories := make([][]historyCall, len(workers))
		for i, operations := range workers {
			wg.Add(1)
			go func(worker int, operations []historyOperation) {
				defer wg.Done()
				<-start
				histories[worker] = recordHistory(b, &clock, operations)
			}(i, operations)
		}
		close(start)
		wg.Wait()
		var calls []historyCall
		for _, history := range histories {
			calls = append(calls, history...)
		}
		calls = append(calls, recordHistory(b, &clock, after)...)
		final := b.Snapshot()
		if !matchesFIFOHistory(capacity, initial, final, calls) {
			return fmt.Errorf("no legal FIFO ordering from %v to %v for calls %+v", initial, final, calls)
		}
		return nil
	})
}

func recordHistory(b *ringbuffer.SyncBuffer[int], clock *uint64, operations []historyOperation) []historyCall {
	calls := make([]historyCall, 0, len(operations))
	for _, op := range operations {
		call := historyCall{operation: op, start: atomic.AddUint64(clock, 1)}
		call.result = invokeHistoryOperation(b, op)
		call.finish = atomic.AddUint64(clock, 1)
		calls = append(calls, call)
		runtime.Gosched()
	}
	return calls
}

func invokeHistoryOperation(b *ringbuffer.SyncBuffer[int], op historyOperation) (result historyResult) {
	switch op.name {
	case "TryPush":
		result.ok = b.TryPush(op.value)
	case "Push":
		result.value, result.ok = b.Push(op.value)
	case "Pop":
		result.value, result.ok = b.Pop()
	case "Peek":
		result.value, result.ok = b.Peek()
	case "At":
		result.value, result.ok = b.At(op.value)
	case "Len":
		result.value = b.Len()
	case "Cap":
		result.value = b.Cap()
	case "IsEmpty":
		result.ok = b.IsEmpty()
	case "IsFull":
		result.ok = b.IsFull()
	case "Clear":
		b.Clear()
	case "Snapshot":
		result.contents = b.Snapshot()
	case "Drain":
		result.contents = b.Drain()
	default:
		panic("unknown history operation: " + op.name)
	}
	return result
}

func matchesFIFOHistory(capacity int, initial, final []int, calls []historyCall) bool {
	// An operation may execute only after every call that completed before
	// its invocation. A bit set tracks which operations have been executed.
	predecessors := make([]uint64, len(calls))
	for i, call := range calls {
		for j, other := range calls {
			if other.finish < call.start {
				predecessors[i] |= uint64(1) << j
			}
		}
	}
	all := uint64(1)<<len(calls) - 1
	var search func([]int, uint64) bool
	search = func(state []int, executed uint64) bool {
		if executed == all {
			return reflect.DeepEqual(append([]int(nil), state...), final)
		}
		for i, call := range calls {
			bit := uint64(1) << i
			if executed&bit != 0 || executed&predecessors[i] != predecessors[i] {
				continue
			}
			next, result := applyFIFOOperation(capacity, state, call.operation)
			if reflect.DeepEqual(result, call.result) && search(next, executed|bit) {
				return true
			}
		}
		return false
	}
	return search(initial, 0)
}

// The reference model is a simple slice queue, independent of ring indexing
// and synchronization. Each branch owns its model slice.
func applyFIFOOperation(capacity int, state []int, op historyOperation) (next []int, result historyResult) {
	next = append([]int(nil), state...)
	switch op.name {
	case "TryPush":
		if len(next) < capacity {
			next = append(next, op.value)
			result.ok = true
		}
	case "Push":
		if len(next) == capacity {
			result.value, result.ok = next[0], true
			next = next[1:]
		}
		next = append(next, op.value)
	case "Pop":
		if len(next) > 0 {
			result.value, result.ok = next[0], true
			next = next[1:]
		}
	case "Peek":
		if len(next) > 0 {
			result.value, result.ok = next[0], true
		}
	case "At":
		if op.value >= 0 && op.value < len(next) {
			result.value, result.ok = next[op.value], true
		}
	case "Len":
		result.value = len(next)
	case "Cap":
		result.value = capacity
	case "IsEmpty":
		result.ok = len(next) == 0
	case "IsFull":
		result.ok = len(next) == capacity
	case "Clear":
		next = nil
	case "Snapshot":
		result.contents = append([]int(nil), next...)
	case "Drain":
		result.contents, next = next, nil
	default:
		panic("unknown history operation: " + op.name)
	}
	return next, result
}
