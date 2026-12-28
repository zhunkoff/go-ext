package ptr_test

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/zhunkoff/go-ext/ptr"
)

func ExampleTo() {
	type options struct {
		Name    *string
		Limit   *int64
		Enabled *bool
	}

	config := options{
		Name:    ptr.To("example"),
		Limit:   ptr.To[int64](10 * 2),
		Enabled: ptr.To(true),
	}
	fmt.Println(*config.Name, *config.Limit, *config.Enabled)
	// Output: example 20 true
}

func ExampleTo_nilValue() {
	p := ptr.To[*int](nil)
	fmt.Println(p != nil, *p == nil)
	// Output: true true
}

func ExampleFrom() {
	fmt.Println(ptr.From(ptr.To(42)))
	// Output: 42
}

func ExampleFrom_nilPointer() {
	var p *int
	fmt.Printf("%d %d %t %q\n", ptr.From(p), ptr.From[int](nil), ptr.From[bool](nil), ptr.From[string](nil))
	// Output: 0 0 false ""
}

func ExampleFromOr() {
	fmt.Println(ptr.FromOr(ptr.To(10), 42))
	fmt.Println(ptr.FromOr(ptr.To(0), 42))
	// Output:
	// 10
	// 0
}

func ExampleFromOr_nilPointer() {
	var p *int
	fmt.Println(ptr.FromOr(p, 42))
	fmt.Println(ptr.FromOr[string](nil, "default"))
	// Output:
	// 42
	// default
}

func ExampleFromOrFunc() {
	fallback := func() int {
		fmt.Println("computing fallback")
		return 42
	}
	fmt.Println(ptr.FromOrFunc(ptr.To(10), fallback))
	fmt.Println(ptr.FromOrFunc(ptr.To(0), fallback))
	fmt.Println(ptr.FromOrFunc[int](nil, fallback))
	// Output:
	// 10
	// 0
	// computing fallback
	// 42
}

func ExampleFromOrFunc_nilCallback() {
	fmt.Println(ptr.FromOrFunc(ptr.To(10), nil))
	// Output: 10
}

func ExampleEqual() {
	fmt.Println(ptr.Equal[int](nil, nil))
	fmt.Println(ptr.Equal(nil, ptr.To(0)))
	fmt.Println(ptr.Equal(ptr.To(1), ptr.To(1)))
	fmt.Println(ptr.Equal(ptr.To(1), ptr.To(2)))
	// Output:
	// true
	// false
	// true
	// false
}

func ExampleEqualFunc() {
	fmt.Println(ptr.EqualFunc(ptr.To([]byte{1, 2}), ptr.To([]byte{1, 2}), bytes.Equal))
	fmt.Println(ptr.EqualFunc[int](nil, nil, nil))
	fmt.Println(ptr.EqualFunc(nil, ptr.To(0), nil))
	fmt.Println(ptr.EqualFunc(ptr.To(0), nil, nil))
	// Output:
	// true
	// true
	// false
	// false
}

func ExampleClone() {
	a := ptr.To(42)
	b := ptr.Clone(a)
	*b = 100
	fmt.Println(*a, *b)
	fmt.Println(ptr.Clone[int](nil) == nil)
	// Output:
	// 42 100
	// true
}

func ExampleCloneFunc() {
	a := ptr.To([]int{1, 2, 3})
	b := ptr.CloneFunc(a, func(v []int) []int {
		return append([]int(nil), v...)
	})
	(*b)[0] = 100
	fmt.Println(*a, *b)
	fmt.Println(ptr.CloneFunc[int](nil, nil) == nil)
	// Output:
	// [1 2 3] [100 2 3]
	// true
}

func ExampleMap() {
	fmt.Println(*ptr.Map(ptr.To(42), strconv.Itoa))
	var missing *int
	fmt.Println(ptr.Map(missing, strconv.Itoa) == nil)
	// Output:
	// 42
	// true
}

func ExampleFlatMap() {
	parse := func(s string) *int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil
		}
		return ptr.To(n)
	}
	fmt.Println(*ptr.FlatMap(ptr.To("42"), parse))
	fmt.Println(ptr.FlatMap(ptr.To("invalid"), parse) == nil)
	fmt.Println(ptr.FlatMap[string, int](nil, parse) == nil)
	// Output:
	// 42
	// true
	// true
}

func ExampleFilter() {
	positive := func(n int) bool { return n > 0 }
	p := ptr.To(10)
	fmt.Println(ptr.Filter(p, positive) == p)
	fmt.Println(ptr.Filter(ptr.To(-1), positive) == nil)
	fmt.Println(ptr.Filter[int](nil, nil) == nil)
	// Output:
	// true
	// true
	// true
}

func ExampleCoalesce() {
	fmt.Println(*ptr.Coalesce(nil, ptr.To(10), ptr.To(20)))
	fmt.Println(*ptr.Coalesce(nil, ptr.To(0), ptr.To(20)))
	fmt.Println(ptr.Coalesce[int](nil, nil) == nil)
	fmt.Println(ptr.Coalesce[int]() == nil)
	// Output:
	// 10
	// 0
	// true
	// true
}

func ExampleCoalesceFunc() {
	p := ptr.CoalesceFunc(
		func() *int { fmt.Println("first"); return nil },
		func() *int { fmt.Println("second"); return ptr.To(42) },
		func() *int { fmt.Println("third"); return ptr.To(99) },
	)
	fmt.Println(*p)
	fmt.Println(ptr.CoalesceFunc[int]() == nil)
	// Output:
	// first
	// second
	// 42
	// true
}

func ExampleCompare() {
	fmt.Println(ptr.Compare[int](nil, nil))
	fmt.Println(ptr.Compare(nil, ptr.To(0)))
	fmt.Println(ptr.Compare(ptr.To(0), nil))
	fmt.Println(ptr.Compare(ptr.To(1), ptr.To(2)))
	fmt.Println(ptr.Compare(ptr.To(2), ptr.To(2)))
	fmt.Println(ptr.Compare(ptr.To("b"), ptr.To("a")))
	// Output:
	// 0
	// -1
	// 1
	// -1
	// 0
	// 1
}

func ExampleCompareFunc() {
	byLength := func(a, b string) int { return len(a) - len(b) }
	fmt.Println(ptr.CompareFunc(nil, ptr.To(""), byLength))
	fmt.Println(ptr.CompareFunc(ptr.To("long"), ptr.To("a"), byLength))
	fmt.Println(ptr.CompareFunc(ptr.To("a"), ptr.To("long"), byLength))
	fmt.Println(ptr.CompareFunc[string](nil, nil, nil))
	// Output:
	// -1
	// 3
	// -3
	// 0
}
