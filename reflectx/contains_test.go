package reflectx_test

import (
	"io"
	"reflect"
	"sync"
	"testing"
	"unsafe"

	"github.com/zhunkoff/go-ext/reflectx"
)

type containmentID int
type containmentOtherID int
type containmentBox[T any] struct{ Value T }
type containmentMarker[T any] struct{}

type containmentMethodType struct{}

func (containmentMethodType) Read([]byte) (int, error) { return 0, nil }

type containmentBase interface{ Zebra(string) bool }

type containmentInterface interface {
	containmentBase
	Alpha(int) string
	hidden([]byte) error
}

type containmentNode struct {
	Next  *containmentNode
	Value int
}

type containmentLeft struct{ Next *containmentRight }
type containmentRight struct {
	Next  *containmentLeft
	Value string
}

type containmentFunc func(containmentFunc) bool
type containmentRecursiveInterface interface {
	Next() containmentRecursiveInterface
	Value() int
}

func checkContainsType[T any](t *testing.T, root reflect.Type, children reflectx.ChildrenFunc, want bool) {
	t.Helper()
	target := reflect.TypeOf((*T)(nil)).Elem()
	if got := reflectx.Contains(root, target, children); got != want {
		t.Errorf("Contains(%v, %v) = %t, want %t", root, target, got, want)
	}
	if got := reflectx.ContainsType[T](root, children); got != want {
		t.Errorf("ContainsType[%v](%v) = %t, want %t", target, root, got, want)
	}
}

func TestContainsExactIdentity(t *testing.T) {
	type alias = containmentID
	callback := func(typ reflect.Type) []reflect.Type {
		t.Fatalf("callback unexpectedly called for %v", typ)
		return nil
	}
	checkContainsType[containmentID](t, reflect.TypeOf(alias(0)), callback, true)
	checkContainsType[alias](t, reflect.TypeOf(containmentID(0)), callback, true)
	checkContainsType[io.Reader](t, reflectx.TypeFor[io.Reader](), callback, true)
	checkContainsType[containmentBox[int]](t, reflect.TypeOf(containmentBox[int]{}), callback, true)
	checkContainsType[containmentID](t, reflect.TypeOf(containmentID(0)), nil, true)
	checkContainsType[containmentOtherID](t, reflect.TypeOf(containmentID(0)), nil, false)
	checkContainsType[int](t, reflect.TypeOf(containmentID(0)), reflectx.StructuralChildren, false)
	checkContainsType[containmentBox[string]](t, reflect.TypeOf(containmentBox[int]{}), reflectx.StructuralChildren, false)
	checkContainsType[io.Reader](t, reflect.TypeOf(containmentMethodType{}), reflectx.StructuralChildren, false)
	checkContainsType[any](t, reflect.TypeOf(0), reflectx.StructuralChildren, false)
	root := reflectx.TypeFor[struct {
		First  containmentMarker[int]
		Second containmentMarker[string]
	}]()
	checkContainsType[containmentMarker[int]](t, root, reflectx.StructuralChildren, true)
	checkContainsType[containmentMarker[string]](t, root, reflectx.StructuralChildren, true)
	checkContainsType[containmentMarker[bool]](t, root, reflectx.StructuralChildren, false)
}

func TestContainsDistinctTypesWithSameName(t *testing.T) {
	type sameName int
	first := reflectx.TypeFor[sameName]()
	second := func() reflect.Type {
		type sameName int
		return reflectx.TypeFor[sameName]()
	}()
	if first == second || first.String() != second.String() {
		t.Fatalf("expected distinct types with the same string, got %v and %v", first, second)
	}

	checkContainsType[sameName](t, second, nil, false)
	checkContainsType[sameName](t, second, reflectx.StructuralChildren, false)
	if reflectx.Contains(first, second, nil) {
		t.Error("Contains matched distinct root and target types with the same name")
	}

	root, target := reflectx.TypeFor[bool](), reflectx.TypeFor[string]()
	graph := map[reflect.Type][]reflect.Type{
		root:   {first, second},
		second: {target},
	}
	var order []reflect.Type
	found := reflectx.Contains(root, target, func(typ reflect.Type) []reflect.Type {
		order = append(order, typ)
		return graph[typ]
	})
	if want := []reflect.Type{root, first, second}; !found || !reflect.DeepEqual(order, want) {
		t.Errorf("Contains = %t, order = %v; want true and %v", found, order, want)
	}
}

func TestContainsNil(t *testing.T) {
	integer := reflect.TypeOf(0)
	text := reflect.TypeOf("")
	callback := func(typ reflect.Type) []reflect.Type {
		t.Fatalf("callback unexpectedly called for %v", typ)
		return nil
	}
	for _, tt := range []struct{ root, target reflect.Type }{
		{nil, integer}, {integer, nil}, {nil, nil},
	} {
		if reflectx.Contains(tt.root, tt.target, callback) {
			t.Errorf("Contains(%v, %v) = true, want false", tt.root, tt.target)
		}
		if reflectx.Contains(tt.root, tt.target, nil) {
			t.Errorf("Contains(%v, %v, nil) = true, want false", tt.root, tt.target)
		}
	}
	checkContainsType[int](t, nil, callback, false)
	checkContainsType[string](t, integer, nil, false)
	checkContainsType[int](t, integer, nil, true)

	for _, tt := range []struct {
		name     string
		children []reflect.Type
		want     bool
	}{
		{"nil slice", nil, false},
		{"empty slice", []reflect.Type{}, false},
		{"nil entries", []reflect.Type{nil, nil}, false},
		{"nil around target", []reflect.Type{nil, text, nil}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			got := reflectx.Contains(integer, text, func(typ reflect.Type) []reflect.Type {
				calls++
				if typ != integer {
					t.Fatalf("callback called for %v, want %v", typ, integer)
				}
				return tt.children
			})
			if got != tt.want || calls != 1 {
				t.Errorf("Contains = %t, calls = %d, want %t and 1", got, calls, tt.want)
			}
		})
	}
	// A typed nil pointer still has a non-nil type and exposes its element.
	checkContainsType[int](t, reflect.TypeOf((*int)(nil)), reflectx.StructuralChildren, true)
}

func TestStructuralChildren(t *testing.T) {
	type embedded struct{ Value int }
	type record struct {
		First string
		embedded
		private bool
		Last    string
	}
	type namedSlice []containmentID
	integer := reflectx.TypeFor[int]()
	text := reflectx.TypeFor[string]()
	boolean := reflectx.TypeFor[bool]()
	errType := reflectx.TypeFor[error]()
	bytes := reflectx.TypeFor[[]byte]()

	for _, tt := range []struct {
		name string
		typ  reflect.Type
		want []reflect.Type
	}{
		{"nil", nil, nil},
		{"pointer", reflectx.TypeFor[*int](), []reflect.Type{integer}},
		{"array", reflectx.TypeFor[[3]int](), []reflect.Type{integer}},
		{"empty array", reflectx.TypeFor[[0]int](), []reflect.Type{integer}},
		{"slice", reflectx.TypeFor[[]int](), []reflect.Type{integer}},
		{"named slice", reflectx.TypeFor[namedSlice](), []reflect.Type{reflectx.TypeFor[containmentID]()}},
		{"channel", reflectx.TypeFor[chan int](), []reflect.Type{integer}},
		{"receive channel", reflectx.TypeFor[<-chan int](), []reflect.Type{integer}},
		{"send channel", reflectx.TypeFor[chan<- int](), []reflect.Type{integer}},
		{"map", reflectx.TypeFor[map[string]int](), []reflect.Type{text, integer}},
		{"map repeated types", reflectx.TypeFor[map[int]int](), []reflect.Type{integer, integer}},
		{"struct", reflectx.TypeFor[record](), []reflect.Type{text, reflectx.TypeFor[embedded](), boolean, text}},
		{"empty struct", reflectx.TypeFor[struct{}](), nil},
		{"function", reflectx.TypeFor[func(int, string) (bool, error)](), []reflect.Type{integer, text, boolean, errType}},
		{"variadic function", reflectx.TypeFor[func(int, ...byte) string](), []reflect.Type{integer, bytes, text}},
		{"parameters only", reflectx.TypeFor[func(int)](), []reflect.Type{integer}},
		{"results only", reflectx.TypeFor[func() string](), []reflect.Type{text}},
		{"empty function", reflectx.TypeFor[func()](), nil},
		{"interface", reflectx.TypeFor[containmentInterface](), []reflect.Type{
			reflectx.TypeFor[func(int) string](),
			reflectx.TypeFor[func(string) bool](),
			reflectx.TypeFor[func([]byte) error](),
		}},
		{"empty interface", reflectx.TypeFor[any](), nil},
		{"concrete methods", reflectx.TypeFor[containmentMethodType](), nil},
		{"bool", boolean, nil},
		{"int", integer, nil},
		{"int8", reflectx.TypeFor[int8](), nil},
		{"int16", reflectx.TypeFor[int16](), nil},
		{"int32", reflectx.TypeFor[int32](), nil},
		{"int64", reflectx.TypeFor[int64](), nil},
		{"uint", reflectx.TypeFor[uint](), nil},
		{"uint8", reflectx.TypeFor[uint8](), nil},
		{"uint16", reflectx.TypeFor[uint16](), nil},
		{"uint32", reflectx.TypeFor[uint32](), nil},
		{"uint64", reflectx.TypeFor[uint64](), nil},
		{"uintptr", reflectx.TypeFor[uintptr](), nil},
		{"float32", reflectx.TypeFor[float32](), nil},
		{"float64", reflectx.TypeFor[float64](), nil},
		{"complex64", reflectx.TypeFor[complex64](), nil},
		{"complex128", reflectx.TypeFor[complex128](), nil},
		{"string", text, nil},
		{"unsafe pointer", reflectx.TypeFor[unsafe.Pointer](), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first := reflectx.StructuralChildren(tt.typ)
			second := reflectx.StructuralChildren(tt.typ)
			if !reflect.DeepEqual(first, tt.want) || !reflect.DeepEqual(second, tt.want) {
				t.Fatalf("StructuralChildren(%v) = %v and %v, want %v", tt.typ, first, second, tt.want)
			}
			if len(first) == 0 {
				return
			}
			first[0] = nil
			if !reflect.DeepEqual(second, tt.want) {
				t.Fatalf("mutating first slice changed second to %v", second)
			}
			second[0] = text
			if first[0] != nil {
				t.Fatal("mutating second slice changed first")
			}
			if third := reflectx.StructuralChildren(tt.typ); !reflect.DeepEqual(third, tt.want) {
				t.Errorf("subsequent StructuralChildren(%v) = %v, want %v", tt.typ, third, tt.want)
			}
		})
	}
}

func TestContainsStructural(t *testing.T) {
	type IDs []containmentID
	type model struct{ Data map[string][]*IDs }
	root := reflectx.TypeFor[model]()
	checkContainsType[containmentID](t, root, reflectx.StructuralChildren, true)
	checkContainsType[IDs](t, root, reflectx.StructuralChildren, true)
	checkContainsType[string](t, root, reflectx.StructuralChildren, true)
	checkContainsType[int](t, root, reflectx.StructuralChildren, false)
	checkContainsType[[]containmentID](t, root, reflectx.StructuralChildren, false)
	checkContainsType[[]byte](t, reflectx.TypeFor[containmentMethodType](), reflectx.StructuralChildren, false)
	checkContainsType[int](t, reflectx.TypeFor[[0]int](), reflectx.StructuralChildren, true)
	checkContainsType[io.Reader](t, reflectx.TypeFor[struct{ Reader io.Reader }](), reflectx.StructuralChildren, true)
	checkContainsType[[]byte](t, reflectx.TypeFor[io.Reader](), reflectx.StructuralChildren, true)
	checkContainsType[byte](t, reflectx.TypeFor[io.Reader](), reflectx.StructuralChildren, true)
	checkContainsType[int](t, reflectx.TypeFor[io.Reader](), reflectx.StructuralChildren, true)
	checkContainsType[error](t, reflectx.TypeFor[io.Reader](), reflectx.StructuralChildren, true)
	checkContainsType[containmentMethodType](t, reflectx.TypeFor[io.Reader](), reflectx.StructuralChildren, false)
	checkContainsType[containmentBase](t, reflectx.TypeFor[containmentInterface](), reflectx.StructuralChildren, false)
	checkContainsType[bool](t, reflectx.TypeFor[containmentInterface](), reflectx.StructuralChildren, true)
	checkContainsType[[]byte](t, reflectx.TypeFor[containmentInterface](), reflectx.StructuralChildren, true)
	checkContainsType[int](t, reflectx.TypeFor[containmentBox[int]](), reflectx.StructuralChildren, true)
	checkContainsType[int](t, reflectx.TypeFor[containmentMarker[int]](), reflectx.StructuralChildren, false)
	checkContainsType[containmentMarker[int]](t, reflectx.TypeFor[containmentMarker[int]](), reflectx.StructuralChildren, true)
}

func TestContainsCustomPolicy(t *testing.T) {
	type model struct {
		Value   *int
		Ignored string
	}
	root := reflectx.TypeFor[model]()
	var policy reflectx.ChildrenFunc = func(typ reflect.Type) []reflect.Type {
		switch typ.Kind() {
		case reflect.Struct:
			field, ok := typ.FieldByName("Value")
			if ok {
				return []reflect.Type{field.Type}
			}
		case reflect.Ptr:
			return []reflect.Type{typ.Elem()}
		}
		return nil
	}
	checkContainsType[int](t, root, policy, true)
	checkContainsType[string](t, root, policy, false)
	checkContainsType[string](t, root, reflectx.StructuralChildren, true)
	// Custom edges can connect types unrelated by reflection.
	checkContainsType[string](t, reflectx.TypeFor[int](), func(reflect.Type) []reflect.Type {
		return []reflect.Type{reflectx.TypeFor[string]()}
	}, true)
}

func TestContainsDFS(t *testing.T) {
	root, a, b := reflectx.TypeFor[int](), reflectx.TypeFor[string](), reflectx.TypeFor[bool]()
	x, y, missing := reflectx.TypeFor[float64](), reflectx.TypeFor[byte](), reflectx.TypeFor[error]()
	graph := map[reflect.Type][]reflect.Type{
		root: {a, b, a, nil},
		a:    {b, x},
		b:    {y, x},
	}
	for _, tt := range []struct {
		name   string
		target reflect.Type
		found  bool
		order  []reflect.Type
	}{
		{"all branches", missing, false, []reflect.Type{root, a, b, y, x}},
		{"shared descendant", b, true, []reflect.Type{root, a}},
		{"early leaf", y, true, []reflect.Type{root, a, b}},
		{"root", root, true, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var order []reflect.Type
			found := reflectx.Contains(root, tt.target, func(typ reflect.Type) []reflect.Type {
				order = append(order, typ)
				return graph[typ]
			})
			if found != tt.found || !reflect.DeepEqual(order, tt.order) {
				t.Errorf("Contains = %t, order = %v; want %t and %v", found, order, tt.found, tt.order)
			}
			if !reflect.DeepEqual(graph[root], []reflect.Type{a, b, a, nil}) ||
				!reflect.DeepEqual(graph[a], []reflect.Type{b, x}) ||
				!reflect.DeepEqual(graph[b], []reflect.Type{y, x}) {
				t.Fatal("search mutated callback-owned slices")
			}
		})
	}
}

func TestContainsCycles(t *testing.T) {
	checkContainsType[int](t, reflectx.TypeFor[containmentNode](), reflectx.StructuralChildren, true)
	checkContainsType[string](t, reflectx.TypeFor[containmentNode](), reflectx.StructuralChildren, false)
	checkContainsType[string](t, reflectx.TypeFor[containmentLeft](), reflectx.StructuralChildren, true)
	checkContainsType[int](t, reflectx.TypeFor[containmentLeft](), reflectx.StructuralChildren, false)
	checkContainsType[bool](t, reflectx.TypeFor[containmentFunc](), reflectx.StructuralChildren, true)
	checkContainsType[int](t, reflectx.TypeFor[containmentFunc](), reflectx.StructuralChildren, false)
	checkContainsType[int](t, reflectx.TypeFor[containmentRecursiveInterface](), reflectx.StructuralChildren, true)
	checkContainsType[string](t, reflectx.TypeFor[containmentRecursiveInterface](), reflectx.StructuralChildren, false)

	root, a, b, target := reflectx.TypeFor[int](), reflectx.TypeFor[bool](), reflectx.TypeFor[byte](), reflectx.TypeFor[string]()
	graph := map[reflect.Type][]reflect.Type{
		root: {root, a, target},
		a:    {root, b},
		b:    {b, a},
	}
	for _, tt := range []struct {
		target reflect.Type
		found  bool
		order  []reflect.Type
	}{
		{target, true, []reflect.Type{root, a, b}},
		{reflectx.TypeFor[error](), false, []reflect.Type{root, a, b, target}},
	} {
		var order []reflect.Type
		found := reflectx.Contains(root, tt.target, func(typ reflect.Type) []reflect.Type {
			order = append(order, typ)
			return graph[typ]
		})
		if found != tt.found || !reflect.DeepEqual(order, tt.order) {
			t.Errorf("Contains = %t, order = %v; want %t and %v", found, order, tt.found, tt.order)
		}
	}
}

func TestContainsReusedChildSlice(t *testing.T) {
	root, a, b := reflectx.TypeFor[int](), reflectx.TypeFor[string](), reflectx.TypeFor[bool]()
	x, y, z := reflectx.TypeFor[float64](), reflectx.TypeFor[byte](), reflectx.TypeFor[error]()
	graph := map[reflect.Type][]reflect.Type{
		root: {a, b, z},
		a:    {x, y},
		b:    {y},
	}
	backing := make([]reflect.Type, 3)
	var previous []reflect.Type
	var order []reflect.Type
	callback := func(typ reflect.Type) []reflect.Type {
		// Verify the library did not modify the slice from the preceding call.
		if previous != nil && !reflect.DeepEqual(backing[:len(previous)], previous) {
			t.Fatalf("callback backing array changed to %v, want %v", backing[:len(previous)], previous)
		}
		order = append(order, typ)
		previous = graph[typ]
		copy(backing, previous)
		return backing[:len(previous)]
	}
	if !reflectx.Contains(root, z, callback) {
		t.Fatal("target lost when callback reused backing array")
	}
	if want := []reflect.Type{root, a, x, y, b}; !reflect.DeepEqual(order, want) {
		t.Errorf("callback order = %v, want %v", order, want)
	}
	if previous != nil && !reflect.DeepEqual(backing[:len(previous)], previous) {
		t.Fatal("search mutated the last returned slice")
	}
}

func TestContainsPanic(t *testing.T) {
	root, a, b := reflectx.TypeFor[int](), reflectx.TypeFor[string](), reflectx.TypeFor[bool]()
	target := reflectx.TypeFor[float64]()
	sentinel := new(int)
	shouldPanic := true
	var order []reflect.Type
	callback := func(typ reflect.Type) []reflect.Type {
		order = append(order, typ)
		if typ == root {
			// The non-matching sibling b makes any continued traversal observable.
			return []reflect.Type{a, b, target}
		}
		if typ == a && shouldPanic {
			panic(sentinel)
		}
		return nil
	}
	func() {
		defer func() {
			if got := recover(); got != sentinel {
				t.Errorf("recovered %v, want original panic %v", got, sentinel)
			}
		}()
		reflectx.Contains(root, target, callback)
	}()
	if want := []reflect.Type{root, a}; !reflect.DeepEqual(order, want) {
		t.Fatalf("interrupted order = %v, want %v", order, want)
	}
	shouldPanic = false
	order = nil
	if !reflectx.Contains(root, target, callback) || !reflect.DeepEqual(order, []reflect.Type{root, a, b}) {
		t.Errorf("subsequent search failed, order = %v", order)
	}
}

func TestContainsReentrant(t *testing.T) {
	root, a, b := reflectx.TypeFor[int](), reflectx.TypeFor[string](), reflectx.TypeFor[bool]()
	var order []reflect.Type
	callback := func(typ reflect.Type) []reflect.Type {
		order = append(order, typ)
		if typ == root {
			if !reflectx.ContainsType[string](root, func(inner reflect.Type) []reflect.Type {
				if inner != root {
					t.Fatalf("unexpected nested callback for %v", inner)
				}
				return []reflect.Type{a}
			}) {
				t.Fatal("nested search failed")
			}
			return []reflect.Type{a, b}
		}
		return nil
	}
	if !reflectx.Contains(root, b, callback) || !reflect.DeepEqual(order, []reflect.Type{root, a}) {
		t.Errorf("outer search failed, order = %v", order)
	}
}

func TestContainsConcurrent(t *testing.T) {
	root := reflectx.TypeFor[containmentNode]()
	integer := reflectx.TypeFor[int]()
	firstChild := reflectx.TypeFor[*containmentNode]()
	var policy reflectx.ChildrenFunc = reflectx.StructuralChildren
	start := make(chan struct{})
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 50; i++ {
				if !reflectx.Contains(root, integer, policy) || reflectx.ContainsType[string](root, policy) {
					t.Error("concurrent search returned unexpected result")
					return
				}
				children := reflectx.StructuralChildren(root)
				if len(children) != 2 || children[0] != firstChild || children[1] != integer {
					t.Errorf("concurrent StructuralChildren = %v", children)
					return
				}
				children[0] = nil
				if next := reflectx.StructuralChildren(root); len(next) != 2 || next[0] != firstChild || next[1] != integer {
					t.Errorf("mutation affected concurrent StructuralChildren: %v", next)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}
