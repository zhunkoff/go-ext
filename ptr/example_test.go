package ptr_test

import (
	"fmt"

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
