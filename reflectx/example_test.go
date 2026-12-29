package reflectx_test

import (
	"fmt"
	"io"

	"github.com/zhunkoff/go-ext/reflectx"
)

func ExampleIsNil() {
	var value any = (*int)(nil)
	fmt.Println(value == nil)
	fmt.Println(reflectx.IsNil(value))
	// Output:
	// false
	// true
}

func ExampleIsNil_nilableValues() {
	fmt.Println(reflectx.IsNil(nil))
	fmt.Println(reflectx.IsNil([]int(nil)))
	fmt.Println(reflectx.IsNil([]int{}))
	fmt.Println(reflectx.IsNil(0))
	// Output:
	// true
	// true
	// false
	// false
}

func ExampleTypeFor() {
	fmt.Println(reflectx.TypeFor[int]())
	fmt.Println(reflectx.TypeFor[*int]())
	fmt.Println(reflectx.TypeFor[[]string]())
	fmt.Println(reflectx.TypeFor[io.Reader]())
	// Output:
	// int
	// *int
	// []string
	// io.Reader
}
