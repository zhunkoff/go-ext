package syncx_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/zhunkoff/go-ext/syncx"
)

func assertValue[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func testValue[T any](t *testing.T, first, second T) {
	t.Helper()
	var zero T
	var empty syncx.Value[T]
	assertValue(t, empty.Get(), zero)

	// Each mutation also works as the first operation on a zero-value Value.
	var set syncx.Value[T]
	set.Set(first)
	assertValue(t, set.Get(), first)
	var swapped syncx.Value[T]
	assertValue(t, swapped.Swap(first), zero)
	assertValue(t, swapped.Get(), first)
	var updated syncx.Value[T]
	calls := 0
	assertValue(t, updated.Update(func(current T) T {
		calls++
		assertValue(t, current, zero)
		return first
	}), first)
	assertValue(t, updated.Get(), first)
	if calls != 1 {
		t.Fatalf("zero-value Update called callback %d times, want 1", calls)
	}

	v := syncx.NewValue(first)
	assertValue(t, v.Get(), first)
	v.Set(second)
	assertValue(t, v.Get(), second)
	assertValue(t, v.Swap(first), second)
	assertValue(t, v.Get(), first)
	calls = 0
	assertValue(t, v.Update(func(current T) T {
		calls++
		assertValue(t, current, first)
		return second
	}), second)
	assertValue(t, v.Get(), second)
	if calls != 1 {
		t.Fatalf("Update called callback %d times, want 1", calls)
	}
	assertValue(t, v.Swap(zero), second)
	assertValue(t, v.Get(), zero)
	assertValue(t, syncx.NewValue(zero).Get(), zero)
}

func TestValueContract(t *testing.T) {
	t.Run("Scalar", func(t *testing.T) { testValue(t, 12, -9) })
	t.Run("String", func(t *testing.T) { testValue(t, "first", "second") })
	t.Run("Pointer", func(t *testing.T) {
		a, b := 1, 2
		testValue(t, &a, &b)
		if got := syncx.NewValue(&a).Get(); got != &a {
			t.Fatal("pointer identity was not preserved")
		}
	})
	t.Run("Struct", func(t *testing.T) {
		type record struct {
			ID   int
			Name string
		}
		testValue(t, record{1, "first"}, record{2, "second"})
	})
	t.Run("Slice", func(t *testing.T) { testValue(t, []int{1, 2}, []int{}) })
	t.Run("Map", func(t *testing.T) { testValue(t, map[string]int{"a": 1}, map[string]int{}) })
	t.Run("Interface", func(t *testing.T) {
		testValue[any](t, 42, "other dynamic type")
		testValue[any](t, (*int)(nil), []int(nil))
		v := syncx.NewValue[any](nil)
		v.Set(map[string]int{"a": 1})
		assertValue[any](t, v.Swap([]int{2}), map[string]int{"a": 1})
		assertValue[any](t, v.Update(func(current any) any {
			assertValue[any](t, current, []int{2})
			return nil
		}), nil)
		assertValue[any](t, v.Get(), nil)
	})
}

func TestValueAssignmentSemantics(t *testing.T) {
	type record struct {
		Number int
		Ptr    *int
		Slice  []int
		Map    map[string]int
	}
	number := 1
	input := record{1, &number, []int{2}, map[string]int{"a": 3}}
	v := syncx.NewValue(input)
	input.Number = 4
	*input.Ptr = 5
	input.Slice[0] = 6
	input.Map["a"] = 7
	got := v.Get()
	if got.Number != 1 || got.Ptr != &number || *got.Ptr != 5 || got.Slice[0] != 6 || got.Map["a"] != 7 {
		t.Fatalf("Get did not preserve assignment semantics: %+v", got)
	}
	got.Number = 9
	got.Slice[0] = 10
	got.Map["a"] = 11
	v.Set(got)
	got.Number = 12
	if current := v.Get(); current.Number != 9 || current.Slice[0] != 10 || current.Map["a"] != 11 {
		t.Fatalf("Set did not copy fields by assignment: %+v", current)
	}
	previous := v.Swap(record{})
	if previous.Number != 9 || previous.Ptr != &number || &previous.Slice[0] != &input.Slice[0] {
		t.Fatalf("Swap did not preserve references: %+v", previous)
	}
	previous.Map["a"] = 13
	if input.Map["a"] != 13 {
		t.Fatal("Swap did not return the same map")
	}
	v.Set(input)
	result := v.Update(func(current record) record {
		current.Number++
		*current.Ptr = 14
		current.Slice[0] = 15
		current.Map["a"] = 16
		return current
	})
	assertValue(t, v.Get(), result)
	if result.Number != 5 || number != 14 || input.Slice[0] != 15 || input.Map["a"] != 16 {
		t.Fatalf("Update did not preserve assignment semantics: %+v", result)
	}
	result.Number = 17
	if v.Get().Number != 5 {
		t.Fatal("changing the returned struct changed the stored struct")
	}
}

type recoveryObservations[T comparable] struct {
	get, swap, update, final T
}

// Run post-panic operations with a deadline so a regression that leaks the
// lock fails the test instead of hanging the test suite.
func verifyRecoveredValue[T comparable](t *testing.T, v *syncx.Value[T], previous, next T) {
	t.Helper()
	done := make(chan recoveryObservations[T], 1)
	go func() {
		got := v.Get()
		v.Set(next)
		old := v.Swap(previous)
		updated := v.Update(func(T) T { return next })
		done <- recoveryObservations[T]{got, old, updated, v.Get()}
	}()
	select {
	case got := <-done:
		want := recoveryObservations[T]{previous, next, next, next}
		if got != want {
			t.Fatalf("operations after recovery got %+v, want %+v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("operations after recovery did not complete")
	}
}

func recoverPanic(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return
}

func TestValueUpdatePanic(t *testing.T) {
	v := syncx.NewValue(10)
	marker := new(int)
	calls := 0
	got := recoverPanic(func() {
		v.Update(func(current int) int {
			calls++
			if current != 10 {
				t.Errorf("callback got %d, want 10", current)
			}
			panic(marker)
		})
	})
	if got != marker || calls != 1 {
		t.Fatalf("recovered %v after %d calls, want marker after one call", got, calls)
	}
	verifyRecoveredValue(t, v, 10, 20)
}

func TestValueNilUpdate(t *testing.T) {
	t.Run("ZeroValue", func(t *testing.T) {
		var v syncx.Value[int]
		if got := recoverPanic(func() { v.Update(nil) }); got == nil {
			t.Fatal("nil callback did not panic")
		}
		verifyRecoveredValue(t, &v, 0, 7)
	})
	t.Run("Initialized", func(t *testing.T) {
		v := syncx.NewValue(10)
		if got := recoverPanic(func() { v.Update(nil) }); got == nil {
			t.Fatal("nil callback did not panic")
		}
		verifyRecoveredValue(t, v, 10, 7)
	})
}

func TestValueUpdatePanicReferencedObjects(t *testing.T) {
	type record struct {
		Number int
		Ptr    *int
	}
	number := 1
	initial := record{10, &number}
	v := syncx.NewValue(initial)
	marker := new(int)
	if got := recoverPanic(func() {
		v.Update(func(current record) record {
			current.Number = 20
			*current.Ptr = 2
			panic(marker)
		})
	}); got != marker {
		t.Fatalf("recovered %v, want marker", got)
	}
	if number != 2 {
		t.Fatal("mutation of referenced object was not retained")
	}
	verifyRecoveredValue(t, v, initial, record{})
}

func TestValueAllocations(t *testing.T) {
	t.Run("Scalar", func(t *testing.T) { testAllocations(t, uint64(1<<40), uint64(1<<41)) })
	t.Run("References", func(t *testing.T) {
		type record struct {
			Ptr   *int
			Slice []int
			Map   map[string]int
		}
		testAllocations(t, record{new(int), []int{1}, map[string]int{"a": 1}}, record{})
	})
	t.Run("Interface", func(t *testing.T) { testAllocations[any](t, []int{1}, (*int)(nil)) })
	t.Run("Large", func(t *testing.T) { testAllocations(t, [4096]byte{1}, [4096]byte{2}) })
}

func testAllocations[T any](t *testing.T, first, second T) {
	t.Helper()
	// Start each method with its own initialized container. Each mutation,
	// including the AllocsPerRun warm-up, replaces the current value with
	// the other preconstructed value.
	values := [2]T{second, first}
	t.Run("Get", func(t *testing.T) {
		v := syncx.NewValue(first)
		var result T
		assertNoAllocations(t, func() { result = v.Get() })
		assertValue(t, result, first)
	})
	t.Run("Set", func(t *testing.T) {
		v := syncx.NewValue(first)
		next := 0
		assertNoAllocations(t, func() {
			v.Set(values[next])
			next ^= 1
		})
		assertValue(t, v.Get(), values[next^1])
	})
	t.Run("Swap", func(t *testing.T) {
		v := syncx.NewValue(first)
		var result T
		next := 0
		assertNoAllocations(t, func() {
			result = v.Swap(values[next])
			next ^= 1
		})
		assertValue(t, result, values[next])
		assertValue(t, v.Get(), values[next^1])
	})
	t.Run("Update", func(t *testing.T) {
		v := syncx.NewValue(first)
		var result T
		next := 0
		update := func(T) T {
			value := values[next]
			next ^= 1
			return value
		}
		assertNoAllocations(t, func() { result = v.Update(update) })
		assertValue(t, result, values[next^1])
		assertValue(t, v.Get(), result)
	})
	t.Run("FirstInitializedOperation", func(t *testing.T) {
		testFirstOperationAllocations(t, first, second, func() *syncx.Value[T] {
			return syncx.NewValue(first)
		})
	})
	t.Run("FirstZeroOperation", func(t *testing.T) {
		var zero T
		testFirstOperationAllocations(t, zero, first, func() *syncx.Value[T] {
			return new(syncx.Value[T])
		})
	})
}

func testFirstOperationAllocations[T any](t *testing.T, initial, replacement T, create func() *syncx.Value[T]) {
	t.Helper()
	t.Run("Get", func(t *testing.T) {
		var result T
		assertNoAllocationsOnFirstOperation(t, create, func(v *syncx.Value[T]) {
			result = v.Get()
		})
		assertValue(t, result, initial)
	})
	t.Run("Set", func(t *testing.T) {
		v := assertNoAllocationsOnFirstOperation(t, create, func(v *syncx.Value[T]) {
			v.Set(replacement)
		})
		assertValue(t, v.Get(), replacement)
	})
	t.Run("Swap", func(t *testing.T) {
		var result T
		v := assertNoAllocationsOnFirstOperation(t, create, func(v *syncx.Value[T]) {
			result = v.Swap(replacement)
		})
		assertValue(t, result, initial)
		assertValue(t, v.Get(), replacement)
	})
	t.Run("Update", func(t *testing.T) {
		var result T
		update := func(T) T { return replacement }
		v := assertNoAllocationsOnFirstOperation(t, create, func(v *syncx.Value[T]) {
			result = v.Update(update)
		})
		assertValue(t, result, replacement)
		assertValue(t, v.Get(), result)
	})
}

const allocationBatchSize = 1000

// AllocsPerRun performs one warm-up and one measured batch. Prepare separate
// containers for both batches so even the measured calls are first operations,
// excluding the allocation of the containers themselves.
func assertNoAllocationsOnFirstOperation[T any](t *testing.T, create func() *syncx.Value[T], run func(*syncx.Value[T])) *syncx.Value[T] {
	t.Helper()
	containers := make([]*syncx.Value[T], 2*allocationBatchSize)
	for i := range containers {
		containers[i] = create()
	}
	next := 0
	assertNoAllocations(t, func() {
		run(containers[next])
		next++
	})
	if next != len(containers) {
		t.Fatalf("tested %d first operations, want %d", next, len(containers))
	}
	return containers[next-1]
}

func assertNoAllocations(t *testing.T, run func()) {
	t.Helper()
	// AllocsPerRun truncates its average to an integer. Measure one complete
	// batch so even a single allocation among many operations is visible.
	if got := testing.AllocsPerRun(1, func() {
		for i := 0; i < allocationBatchSize; i++ {
			run()
		}
	}); got != 0 {
		t.Errorf("got %g allocations in %d operations, want 0", got, allocationBatchSize)
	}
}
