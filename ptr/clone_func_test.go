package ptr_test

import (
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func checkCloneFuncNil[T any](t *testing.T) {
	t.Helper()
	var input *T
	calls := 0
	callback := func(T) T {
		calls++
		panic("unexpected invocation")
	}
	if ptr.CloneFunc(input, callback) != nil || ptr.CloneFunc[T](nil, callback) != nil || calls != 0 {
		t.Fatalf("nil pointer result or invocation count incorrect: %d calls", calls)
	}
	if ptr.CloneFunc(input, nil) != nil || ptr.CloneFunc[T](nil, nil) != nil {
		t.Fatal("nil pointer must return nil with a nil callback")
	}
}

func TestCloneFuncNil(t *testing.T) {
	checkCloneFuncNil[int](t)
	checkCloneFuncNil[struct{}](t)
	checkCloneFuncNil[*int](t)
	checkCloneFuncNil[[]int](t)
	checkCloneFuncNil[map[int]int](t)
	checkCloneFuncNil[chan int](t)
	checkCloneFuncNil[func()](t)
	checkCloneFuncNil[any](t)
}

func checkCloneFuncValue[T any](t *testing.T, input, result T) {
	t.Helper()
	p := ptr.To(input)
	calls := 0
	var got *T = ptr.CloneFunc(p, func(v T) T {
		calls++
		if !reflect.DeepEqual(v, input) {
			t.Errorf("callback received %#v, want %#v", v, input)
		}
		return result
	})
	if got == nil || !reflect.DeepEqual(*got, result) || calls != 1 {
		t.Fatalf("CloneFunc(%#v) = %#v after %d calls, want pointer to %#v after one call", input, got, calls, result)
	}
	if reflect.TypeOf(p).Elem().Size() > 0 && got == p {
		t.Fatal("CloneFunc reused original storage")
	}
}

func TestCloneFuncValues(t *testing.T) {
	type id int
	type record struct {
		Number int
		Name   string
	}
	type namedSlice []int
	checkCloneFuncValue(t, 0, 42)
	checkCloneFuncValue(t, 42, 0)
	checkCloneFuncValue(t, false, true)
	checkCloneFuncValue(t, "test", "copied")
	checkCloneFuncValue(t, id(1), id(2))
	checkCloneFuncValue(t, record{}, record{1, "one"})
	checkCloneFuncValue(t, [2]int{1, 2}, [2]int{})
	checkCloneFuncValue(t, struct{}{}, struct{}{})
	checkCloneFuncValue(t, [0]int{}, [0]int{})
	checkCloneFuncValue(t, ptr.To(1), ptr.To(2))
	checkCloneFuncValue(t, namedSlice{1, 2}, namedSlice{3})
	checkCloneFuncValue(t, map[int]int{1: 2}, map[int]int{3: 4})
	checkCloneFuncValue(t, make(chan int), make(chan int))
	checkCloneFuncValue[any](t, "value", []int{1, 2})
	checkCloneFuncValue[any](t, []int{1, 2}, 10)
	checkCloneFuncValue[*int](t, nil, ptr.To(1))
	checkCloneFuncValue[*int](t, ptr.To(1), nil)
	checkCloneFuncValue[*int](t, nil, nil)
	checkCloneFuncValue[[]int](t, nil, []int{1})
	checkCloneFuncValue[[]int](t, []int{1}, nil)
	checkCloneFuncValue[map[int]int](t, nil, map[int]int{1: 2})
	checkCloneFuncValue[map[int]int](t, map[int]int{1: 2}, nil)
	checkCloneFuncValue[chan int](t, nil, make(chan int))
	checkCloneFuncValue[chan int](t, make(chan int), nil)
	checkCloneFuncValue[func()](t, nil, nil)
	checkCloneFuncValue[any](t, nil, 1)
	checkCloneFuncValue[any](t, 1, nil)
	checkCloneFuncValue[any](t, (*int)(nil), (*int)(nil))
}

func TestCloneFuncFunctions(t *testing.T) {
	calls := 0
	input := func() int { return 1 }
	callback := func(v func() int) func() int {
		calls++
		if v == nil || v() != 1 {
			t.Fatal("incorrect callback input")
		}
		return func() int { return 2 }
	}
	got := ptr.CloneFunc(&input, callback)
	if got == nil || *got == nil || (*got)() != 2 || calls != 1 {
		t.Fatal("incorrect function clone or invocation count")
	}
	input = nil
	got = ptr.CloneFunc(&input, func(v func() int) func() int {
		calls++
		if v != nil {
			t.Fatal("expected nil input function")
		}
		return func() int { return 3 }
	})
	if got == nil || *got == nil || (*got)() != 3 || calls != 2 {
		t.Fatal("nil function was not passed to callback")
	}
	got = ptr.CloneFunc(got, func(v func() int) func() int {
		calls++
		if v == nil || v() != 3 {
			t.Fatal("incorrect function input")
		}
		return nil
	})
	if got == nil || *got != nil || calls != 3 {
		t.Fatal("nil callback result was not preserved")
	}
}

func TestCloneFuncIndependentCopies(t *testing.T) {
	original, result := 1, 2
	callback := func(v int) int { return result + v }
	first := ptr.CloneFunc(&original, callback)
	second := ptr.CloneFunc(&original, callback)
	if first == &original || second == &original || first == second || *first != 3 || *second != 3 {
		t.Fatal("CloneFunc did not produce independent result storage")
	}
	*first = 4
	if original != 1 || result != 2 || *second != 3 {
		t.Fatal("modifying the clone affected another value")
	}
	original, result = 5, 6
	if *first != 4 || *second != 3 {
		t.Fatal("modifying inputs affected existing clones")
	}
	*second = 7
	if original != 5 || result != 6 || *first != 4 {
		t.Fatal("modifying second clone affected another value")
	}
}

func TestCloneFuncAssignment(t *testing.T) {
	type record struct {
		Number  int
		Array   [1]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	original := record{1, [1]int{2}, ptr.To(3), []int{4}, map[int]int{5: 6}}
	result := record{7, [1]int{8}, ptr.To(9), []int{10}, map[int]int{11: 12}}
	cloned := ptr.CloneFunc(&original, func(v record) record {
		if !reflect.DeepEqual(v, original) || v.Pointer != original.Pointer {
			t.Fatal("incorrect callback input")
		}
		v.Number, v.Array[0] = 100, 200
		*v.Pointer = 30
		v.Slice[0] = 40
		v.Map[5] = 60
		v.Pointer, v.Slice, v.Map = nil, nil, nil
		return result
	})
	if original.Number != 1 || original.Array[0] != 2 || *original.Pointer != 30 || original.Slice[0] != 40 || original.Map[5] != 60 {
		t.Fatalf("unexpected callback input semantics: %+v", original)
	}
	if cloned == &result || cloned.Pointer != result.Pointer || !reflect.DeepEqual(*cloned, result) {
		t.Fatal("incorrect copied callback result")
	}
	cloned.Number, cloned.Array[0] = 70, 80
	*cloned.Pointer = 90
	cloned.Slice[0] = 100
	cloned.Map[11] = 120
	cloned.Pointer, cloned.Slice, cloned.Map = nil, nil, nil
	if result.Number != 7 || result.Array[0] != 8 || *result.Pointer != 90 || result.Slice[0] != 100 || result.Map[11] != 120 {
		t.Fatalf("unexpected callback result semantics: %+v", result)
	}
}

func TestCloneFuncCopyStrategies(t *testing.T) {
	slice := []int{1, 2}
	independent := ptr.CloneFunc(&slice, func(v []int) []int { return append([]int(nil), v...) })
	shared := ptr.CloneFunc(&slice, func(v []int) []int { return v })
	(*independent)[0] = 10
	if slice[0] != 1 || (*shared)[0] != 1 {
		t.Fatal("independent slice copy shares original storage")
	}
	(*shared)[0] = 20
	if slice[0] != 20 || (*independent)[0] != 10 {
		t.Fatal("shared slice copy did not preserve aliasing")
	}
	slice[1] = 30
	if (*shared)[1] != 30 || (*independent)[1] != 2 {
		t.Fatal("slice copy strategy did not preserve specified ownership")
	}
	*shared = nil
	if slice == nil {
		t.Fatal("replacing copied slice header affected original")
	}
}

func TestCloneFuncPanics(t *testing.T) {
	t.Run("nil callback", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("nil callback did not panic")
			}
		}()
		ptr.CloneFunc(ptr.To(1), nil)
	})
	t.Run("callback panic", func(t *testing.T) {
		const sentinel = "clone panic"
		calls := 0
		defer func() {
			if got := recover(); got != sentinel || calls != 1 {
				t.Errorf("recovered %v after %d calls, want %q after one call", got, calls, sentinel)
			}
		}()
		ptr.CloneFunc(ptr.To(1), func(int) int { calls++; panic(sentinel) })
	})
}
