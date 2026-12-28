package ptr_test

import (
	"reflect"
	"testing"

	"github.com/zhunkoff/go-ext/ptr"
)

func checkCloneNil[T any](t *testing.T) {
	t.Helper()
	var input *T
	var got *T = ptr.Clone(input)
	if got != nil || ptr.Clone[T](nil) != nil {
		t.Fatal("nil pointer must clone to nil")
	}
}

func TestCloneNil(t *testing.T) {
	checkCloneNil[int](t)
	checkCloneNil[struct{}](t)
	checkCloneNil[*int](t)
	checkCloneNil[[]int](t)
	checkCloneNil[map[int]int](t)
	checkCloneNil[chan int](t)
	checkCloneNil[func()](t)
	checkCloneNil[any](t)
}

func checkCloneValue[T any](t *testing.T, value T) {
	t.Helper()
	input := ptr.To(value)
	var got *T = ptr.Clone(input)
	if got == nil || !reflect.DeepEqual(*got, value) {
		t.Fatalf("Clone(%#v) = %#v, want pointer to copied value", value, got)
	}
	if reflect.TypeOf(input).Elem().Size() > 0 && got == input {
		t.Fatal("Clone reused original storage")
	}
}

func TestCloneValues(t *testing.T) {
	type id int
	type record struct {
		Number int
		Name   string
	}
	type namedSlice []int
	checkCloneValue(t, 0)
	checkCloneValue(t, 42)
	checkCloneValue(t, false)
	checkCloneValue(t, true)
	checkCloneValue(t, 1.25)
	checkCloneValue(t, "")
	checkCloneValue(t, "test")
	checkCloneValue(t, id(7))
	checkCloneValue(t, record{})
	checkCloneValue(t, record{1, "one"})
	checkCloneValue(t, [2]int{})
	checkCloneValue(t, [2]int{1, 2})
	checkCloneValue(t, [0]int{})
	checkCloneValue(t, struct{}{})
	checkCloneValue(t, ptr.To(1))
	checkCloneValue(t, namedSlice{1, 2})
	checkCloneValue(t, map[int]int{1: 2})
	checkCloneValue(t, make(chan int))
	checkCloneValue[any](t, "value")
	checkCloneValue[any](t, []int{1, 2})
	checkCloneValue[any](t, (*int)(nil))
	checkCloneValue[*int](t, nil)
	checkCloneValue[[]int](t, nil)
	checkCloneValue[map[int]int](t, nil)
	checkCloneValue[chan int](t, nil)
	checkCloneValue[func()](t, nil)
	checkCloneValue[any](t, nil)
}

func TestCloneFunction(t *testing.T) {
	calls := 0
	fn := func() { calls++ }
	var cloned *func() = ptr.Clone(&fn)
	if cloned == nil || *cloned == nil || cloned == &fn {
		t.Fatal("Clone did not copy function value to independent storage")
	}
	(*cloned)()
	if calls != 1 {
		t.Fatalf("copied function made %d calls, want 1", calls)
	}
	fn = nil
	(*cloned)()
	if calls != 2 {
		t.Fatalf("copied function made %d calls, want 2", calls)
	}
	fn = func() { calls += 10 }
	*cloned = nil
	fn()
	if calls != 12 {
		t.Fatal("replacing copied function affected original")
	}
}

func TestCloneIndependentCopies(t *testing.T) {
	original := 1
	first := ptr.Clone(&original)
	second := ptr.Clone(&original)
	if first == &original || second == &original || first == second || *first != 1 || *second != 1 {
		t.Fatal("Clone did not produce independent copies")
	}
	*first = 2
	if original != 1 || *second != 1 {
		t.Fatal("modifying the clone affected original or second clone")
	}
	original = 3
	if *first != 2 || *second != 1 {
		t.Fatal("modifying original affected clones")
	}
	*second = 4
	if original != 3 || *first != 2 {
		t.Fatal("modifying second clone affected original or first clone")
	}
}

func TestCloneZeroSized(t *testing.T) {
	original := struct{}{}
	first := ptr.Clone(&original)
	second := ptr.Clone(&original)
	if first == nil || second == nil || *first != original || *second != original {
		t.Fatal("zero-sized value must clone to a non-nil pointer to the same value")
	}
	// Go permits pointers to distinct zero-sized values to compare equal.
}

func TestCloneShallowCopy(t *testing.T) {
	type record struct {
		Number  int
		Array   [2]int
		Pointer *int
		Slice   []int
		Map     map[int]int
	}
	original := record{1, [2]int{2, 3}, ptr.To(4), []int{5}, map[int]int{6: 7}}
	cloned := ptr.Clone(&original)
	if cloned == &original || cloned.Pointer != original.Pointer || !reflect.DeepEqual(*cloned, original) {
		t.Fatal("Clone did not preserve assignment semantics")
	}
	cloned.Number, cloned.Array[0] = 10, 20
	*cloned.Pointer = 40
	cloned.Slice[0] = 50
	cloned.Map[6] = 70
	if original.Number != 1 || original.Array[0] != 2 || *original.Pointer != 40 || original.Slice[0] != 50 || original.Map[6] != 70 {
		t.Fatalf("unexpected shallow-copy behavior: %+v", original)
	}
	original.Number, original.Array[1] = 11, 33
	*original.Pointer = 44
	original.Slice[0] = 55
	original.Map[6] = 77
	if cloned.Number != 10 || cloned.Array != [2]int{20, 3} || *cloned.Pointer != 44 || cloned.Slice[0] != 55 || cloned.Map[6] != 77 {
		t.Fatalf("unexpected cloned value: %+v", *cloned)
	}
	cloned.Pointer, cloned.Slice, cloned.Map = nil, nil, nil
	if original.Pointer == nil || original.Slice == nil || original.Map == nil {
		t.Fatal("replacing references affected original")
	}
}

func TestCloneOneLevel(t *testing.T) {
	var inner *int
	cloned := ptr.Clone(&inner)
	if cloned == nil || cloned == &inner || *cloned != nil {
		t.Fatal("Clone must preserve non-nil outer pointer and nil inner pointer")
	}
	*cloned = ptr.To(42)
	if inner != nil {
		t.Fatal("replacing inner value in clone affected original")
	}
}
