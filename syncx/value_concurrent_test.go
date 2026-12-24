package syncx_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zhunkoff/go-ext/syncx"
)

func runWorkers(t *testing.T, workers int, work func(int)) {
	t.Helper()
	var ready, wg sync.WaitGroup
	start := make(chan struct{})
	ready.Add(workers)
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(worker int) {
			defer wg.Done()
			ready.Done()
			<-start
			work(worker)
		}(i)
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	ready.Wait()
	close(start)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("concurrent operations did not complete")
	}
}

func TestValueConcurrentReadersWriters(t *testing.T) {
	type record struct {
		First, Second, Third int
	}
	const workers, iterations = 8, 2000
	var v syncx.Value[record]
	runWorkers(t, workers, func(worker int) {
		for i := 1; i <= iterations; i++ {
			if worker < workers/2 {
				value := worker*iterations + i
				v.Set(record{value, -value, value * 2})
				continue
			}
			got := v.Get()
			if got.First < 0 || got.First > workers/2*iterations || got.Second != -got.First || got.Third != got.First*2 {
				t.Errorf("inconsistent observation: %+v", got)
				return
			}
		}
	})
	got := v.Get()
	if got.First <= 0 || got.First > workers/2*iterations || got.First%iterations != 0 || got.Second != -got.First || got.Third != got.First*2 {
		t.Fatalf("unexpected final value: %+v", got)
	}
}

func TestValueConcurrentSwaps(t *testing.T) {
	const workers, iterations = 8, 500
	const total = workers * iterations
	var v syncx.Value[int]
	var results [workers][iterations]int
	runWorkers(t, workers, func(worker int) {
		for i := 0; i < iterations; i++ {
			results[worker][i] = v.Swap(worker*iterations + i + 1)
		}
	})
	// Each exchange connects its returned value to its unique submitted value.
	// Starting at zero, the chain must visit every submission once, preserve
	// the program order of each worker, and end at the final stored value.
	var successor [total + 1]int
	for worker, values := range results {
		for i, old := range values {
			if old < 0 || old > total || successor[old] != 0 {
				t.Fatalf("unexpected or duplicate previous value %d", old)
			}
			successor[old] = worker*iterations + i + 1
		}
	}
	var seen [total + 1]bool
	var nextIteration [workers]int
	current := 0
	for i := 0; i < total; i++ {
		next := successor[current]
		if next == 0 || seen[next] {
			t.Fatalf("exchange chain ended or repeated after %d of %d exchanges at value %d", i, total, current)
		}
		worker, iteration := (next-1)/iterations, (next-1)%iterations
		if iteration != nextIteration[worker] {
			t.Fatalf("worker %d exchanged iteration %d before expected iteration %d", worker, iteration, nextIteration[worker])
		}
		nextIteration[worker]++
		seen[next] = true
		current = next
	}
	if final := v.Get(); final != current {
		t.Fatalf("final value %d, want exchange chain endpoint %d", final, current)
	}
}

func TestValueConcurrentUpdates(t *testing.T) {
	const workers, iterations = 8, 500
	var v syncx.Value[int]
	var results [workers][iterations]int
	runWorkers(t, workers, func(worker int) {
		for i := 0; i < iterations; i++ {
			var calls int32
			results[worker][i] = v.Update(func(current int) int {
				atomic.AddInt32(&calls, 1)
				return current + 1
			})
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Errorf("worker %d iteration %d: callback called %d times, want 1", worker, i, got)
			}
		}
	})
	const total = workers * iterations
	if got := v.Get(); got != total {
		t.Fatalf("final value %d, want %d", got, total)
	}
	var seen [total + 1]bool
	for worker, values := range results {
		previous := 0
		for _, value := range values {
			if value <= 0 || value > total || seen[value] {
				t.Fatalf("unexpected or duplicate update result %d", value)
			}
			if value <= previous {
				t.Fatalf("worker %d: update result %d did not follow previous result %d", worker, value, previous)
			}
			seen[value] = true
			previous = value
		}
	}
}

type operationKind int

const (
	getOperation operationKind = iota
	setOperation
	swapOperation
	updateOperation
)

type observation struct {
	kind       operationKind
	start, end uint32
	result     int
}

// A legal sequential history preserves the order of non-overlapping calls,
// their observed return values, and the final state. Four calls per round
// keep the search exhaustive and small even when all calls overlap.
func legalHistory(history []observation, used uint, current, final int) bool {
	if used == (1<<len(history))-1 {
		return current == final
	}
	for i, op := range history {
		bit := uint(1 << i)
		if used&bit != 0 {
			continue
		}
		ready := true
		for j, predecessor := range history {
			if used&(1<<j) == 0 && predecessor.end < op.start {
				ready = false
				break
			}
		}
		if !ready {
			continue
		}
		next := current
		switch op.kind {
		case getOperation:
			if op.result != current {
				continue
			}
		case setOperation:
			next = 100
		case swapOperation:
			if op.result != current {
				continue
			}
			next = 200
		case updateOperation:
			next = current + 1
			if op.result != next {
				continue
			}
		}
		if legalHistory(history, used|bit, next, final) {
			return true
		}
	}
	return false
}

func TestValueConcurrentMixed(t *testing.T) {
	const rounds = 200
	v := syncx.NewValue(0)
	for round := 0; round < rounds; round++ {
		initial := v.Get()
		var history [4]observation
		var clock uint32
		runWorkers(t, len(history), func(worker int) {
			op := observation{kind: operationKind(worker)}
			op.start = atomic.AddUint32(&clock, 1)
			switch op.kind {
			case getOperation:
				op.result = v.Get()
			case setOperation:
				v.Set(100)
			case swapOperation:
				op.result = v.Swap(200)
			case updateOperation:
				op.result = v.Update(func(current int) int { return current + 1 })
			}
			op.end = atomic.AddUint32(&clock, 1)
			history[worker] = op
		})
		final := v.Get()
		if !legalHistory(history[:], 0, initial, final) {
			t.Fatalf("round %d: no legal history for initial %d, calls %+v, final %d", round, initial, history, final)
		}
	}
}
