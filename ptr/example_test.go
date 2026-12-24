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
