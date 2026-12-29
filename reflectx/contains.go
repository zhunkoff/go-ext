package reflectx

import "reflect"

// ChildrenFunc returns the immediate child types of t in traversal order.
// A nil or empty result has no children, and nil entries are skipped.
//
// Contains calls the function synchronously at most once per distinct,
// non-nil, non-matching type. The returned slice is owned by the function
// and is read-only to the search. Its backing array may be reused on the
// next invocation within the same search.
// Independent searches may call the function concurrently, so callers must
// synchronize any shared state, including mutation of returned slices while
// those slices are being read.
type ChildrenFunc func(t reflect.Type) []reflect.Type

// Contains reports whether target occurs in the type graph rooted at root.
// It compares exact reflect.Type identity, including the root, and performs
// a left-to-right depth-first search using children to define the graph.
// Each type is visited at most once, even in cyclic graphs.
//
// A nil root or target returns false. A nil children function restricts the
// search to the root. On a match, Contains returns immediately without calling
// children for the matching type or visiting any remaining branches.
// A panic from children propagates to the caller and terminates the search.
//
// Each call has independent traversal state. Concurrent and nested searches
// are safe, provided callers synchronize any shared state in children.
func Contains(root, target reflect.Type, children ChildrenFunc) bool {
	if root == nil || target == nil {
		return false
	}
	if root == target {
		return true
	}
	if children == nil {
		return false
	}

	visited := make(map[reflect.Type]struct{})
	stack := []reflect.Type{root}
	for len(stack) > 0 {
		last := len(stack) - 1
		t := stack[last]
		stack = stack[:last]
		if t == nil {
			continue
		}
		if t == target {
			return true
		}
		if _, ok := visited[t]; ok {
			continue
		}
		visited[t] = struct{}{}

		// Copy children onto our stack in reverse order to preserve DFS order
		// and allow the callback to reuse its slice on the next invocation.
		next := children(t)
		for i := len(next) - 1; i >= 0; i-- {
			stack = append(stack, next[i])
		}
	}
	return false
}

// ContainsType reports whether the exact type T occurs in the type graph
// rooted at root. It has the same traversal, nil handling, and concurrency
// semantics as Contains, including for interface type arguments.
func ContainsType[T any](root reflect.Type, children ChildrenFunc) bool {
	return Contains(root, TypeFor[T](), children)
}

// StructuralChildren returns the immediate child types exposed by reflection.
// Pointers, arrays, slices, and channels yield their element type. Maps yield
// the key followed by the value. Structs yield all field types in declaration
// order, including unexported and embedded fields. Functions yield parameter
// types followed by result types in declaration order. A variadic parameter
// yields its slice type. Interfaces yield method signature types in the order
// returned by reflect.Type.Method. Other kinds have no children.
//
// Nil input and types without children return nil. Repeated child types are
// retained. Each non-empty result is a separate slice owned by the caller.
// Concurrent calls are safe.
//
// Structural traversal excludes concrete method sets and synthetic underlying
// types. Generic type arguments are discoverable only when exposed through
// structural components. Interface traversal exposes the combined method set,
// which may omit the identity of embedded interfaces. It cannot discover
// concrete implementations, dynamic values, or constraint-only interfaces.
func StructuralChildren(t reflect.Type) []reflect.Type {
	if t == nil {
		return nil
	}

	switch t.Kind() {
	case reflect.Ptr, reflect.Array, reflect.Slice, reflect.Chan:
		return []reflect.Type{t.Elem()}
	case reflect.Map:
		return []reflect.Type{t.Key(), t.Elem()}
	case reflect.Struct:
		count := t.NumField()
		if count == 0 {
			return nil
		}
		children := make([]reflect.Type, count)
		for i := range children {
			children[i] = t.Field(i).Type
		}
		return children
	case reflect.Func:
		inputs, outputs := t.NumIn(), t.NumOut()
		if inputs+outputs == 0 {
			return nil
		}
		children := make([]reflect.Type, inputs+outputs)
		for i := 0; i < inputs; i++ {
			children[i] = t.In(i)
		}
		for i := 0; i < outputs; i++ {
			children[inputs+i] = t.Out(i)
		}
		return children
	case reflect.Interface:
		count := t.NumMethod()
		if count == 0 {
			return nil
		}
		children := make([]reflect.Type, count)
		for i := range children {
			children[i] = t.Method(i).Type
		}
		return children
	default:
		return nil
	}
}
