package reflectx_test

import (
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"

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

func ExampleContains() {
	type ID int
	type Alias = ID
	root := reflectx.TypeFor[ID]()
	fmt.Println(reflectx.Contains(root, reflectx.TypeFor[Alias](), nil))
	fmt.Println(reflectx.Contains(root, reflectx.TypeFor[int](), nil))
	fmt.Println(reflectx.Contains(root, nil, nil))
	fmt.Println(reflectx.Contains(nil, root, reflectx.StructuralChildren))
	// Output:
	// true
	// false
	// false
	// false
}

func ExampleContainsType() {
	type Model struct {
		Data map[string][]*int
	}
	root := reflect.TypeOf(Model{})
	fmt.Println(reflectx.ContainsType[int](root, reflectx.StructuralChildren))
	fmt.Println(reflectx.ContainsType[string](root, reflectx.StructuralChildren))
	fmt.Println(reflectx.ContainsType[bool](root, reflectx.StructuralChildren))
	// Output:
	// true
	// true
	// false
}

func ExampleContains_depthFirst() {
	root := reflectx.TypeFor[[]map[string]int]()
	target := reflectx.TypeFor[int]()
	children := func(t reflect.Type) []reflect.Type {
		fmt.Println(t)
		return reflectx.StructuralChildren(t)
	}
	fmt.Println(reflectx.Contains(root, target, children))
	// Output:
	// []map[string]int
	// map[string]int
	// string
	// true
}

func ExampleContains_customPolicy() {
	type Model struct {
		Value   *int
		Ignored string
	}
	var children reflectx.ChildrenFunc = func(t reflect.Type) []reflect.Type {
		switch t.Kind() {
		case reflect.Ptr:
			return []reflect.Type{t.Elem()}
		case reflect.Struct:
			if field, ok := t.FieldByName("Value"); ok {
				return []reflect.Type{field.Type}
			}
		}
		return nil
	}
	root := reflectx.TypeFor[Model]()
	fmt.Println(reflectx.ContainsType[int](root, children))
	fmt.Println(reflectx.ContainsType[string](root, children))
	// Output:
	// true
	// false
}

func ExampleStructuralChildren() {
	root := reflectx.TypeFor[map[int]int]()
	first := reflectx.StructuralChildren(root)
	second := reflectx.StructuralChildren(root)
	first[0] = reflectx.TypeFor[string]()
	fmt.Println(first)
	fmt.Println(second)
	fmt.Println(reflectx.StructuralChildren(nil) == nil)
	// Output:
	// [string int]
	// [int int]
	// true
}

func ExampleContains_reusedChildSlice() {
	type Model struct {
		Data    map[string]int
		Enabled bool
	}
	var buffer []reflect.Type
	children := func(t reflect.Type) []reflect.Type {
		buffer = append(buffer[:0], reflectx.StructuralChildren(t)...)
		return buffer
	}
	fmt.Println(reflectx.ContainsType[bool](reflectx.TypeFor[Model](), children))
	// Output:
	// true
}

func ExampleContains_concurrent() {
	type Node struct {
		Next  *Node
		Value int
	}
	root := reflectx.TypeFor[Node]()
	var foundInt, foundString bool
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		foundInt = reflectx.ContainsType[int](root, reflectx.StructuralChildren)
	}()
	go func() {
		defer wg.Done()
		foundString = reflectx.ContainsType[string](root, reflectx.StructuralChildren)
	}()
	wg.Wait()
	fmt.Println(foundInt, foundString)
	// Output:
	// true false
}

func ExampleContains_callbackPanic() {
	defer func() {
		fmt.Println(recover())
	}()
	reflectx.Contains(reflectx.TypeFor[int](), reflectx.TypeFor[string](), func(reflect.Type) []reflect.Type {
		panic("invalid traversal policy")
	})
	// Output:
	// invalid traversal policy
}

func ExampleContainsType_reflectionLimits() {
	type Box[T any] struct{ Value T }
	type Marker[T any] struct{}
	fmt.Println(reflectx.ContainsType[int](reflectx.TypeFor[Box[int]](), reflectx.StructuralChildren))
	fmt.Println(reflectx.ContainsType[int](reflectx.TypeFor[Marker[int]](), reflectx.StructuralChildren))
	reader := reflectx.TypeFor[io.Reader]()
	fmt.Println(reflectx.ContainsType[[]byte](reader, reflectx.StructuralChildren))
	fmt.Println(reflectx.ContainsType[*strings.Reader](reader, reflectx.StructuralChildren))
	// Output:
	// true
	// false
	// true
	// false
}
