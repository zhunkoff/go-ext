package reflectx_test

import (
	"io"
	"reflect"
	"testing"
	"unsafe"

	"github.com/zhunkoff/go-ext/reflectx"
)

type typeForBox[T any] struct{ Value T }

func checkTypeFor[T any](t *testing.T, want reflect.Type) {
	t.Helper()
	if got := reflectx.TypeFor[T](); got == nil || got != want {
		t.Errorf("TypeFor[%v]() = %v, want %v", want, got, want)
	}
}

func TestTypeFor(t *testing.T) {
	type namedInt int
	type otherInt int
	type alias = namedInt
	type record struct{ Value string }
	type namedPointer *int

	checkTypeFor[bool](t, reflect.TypeOf(false))
	checkTypeFor[int](t, reflect.TypeOf(0))
	checkTypeFor[float64](t, reflect.TypeOf(0.0))
	checkTypeFor[complex128](t, reflect.TypeOf(0i))
	checkTypeFor[string](t, reflect.TypeOf(""))
	checkTypeFor[namedInt](t, reflect.TypeOf(namedInt(0)))
	checkTypeFor[otherInt](t, reflect.TypeOf(otherInt(0)))
	checkTypeFor[alias](t, reflect.TypeOf(namedInt(0)))
	checkTypeFor[record](t, reflect.TypeOf(record{}))
	checkTypeFor[struct{ Value string }](t, reflect.TypeOf(struct{ Value string }{}))
	checkTypeFor[*int](t, reflect.TypeOf((*int)(nil)))
	checkTypeFor[**int](t, reflect.TypeOf((**int)(nil)))
	checkTypeFor[namedPointer](t, reflect.TypeOf(namedPointer(nil)))
	checkTypeFor[unsafe.Pointer](t, reflect.TypeOf(unsafe.Pointer(nil)))
	checkTypeFor[[3]int](t, reflect.TypeOf([3]int{}))
	checkTypeFor[[]string](t, reflect.TypeOf([]string(nil)))
	checkTypeFor[map[string]int](t, reflect.TypeOf(map[string]int(nil)))
	checkTypeFor[chan int](t, reflect.TypeOf((chan int)(nil)))
	checkTypeFor[<-chan int](t, reflect.TypeOf((<-chan int)(nil)))
	checkTypeFor[chan<- int](t, reflect.TypeOf((chan<- int)(nil)))
	checkTypeFor[func(string) error](t, reflect.TypeOf((func(string) error)(nil)))
	checkTypeFor[typeForBox[int]](t, reflect.TypeOf(typeForBox[int]{}))
	checkTypeFor[typeForBox[string]](t, reflect.TypeOf(typeForBox[string]{}))
	checkTypeFor[typeForBox[any]](t, reflect.TypeOf(typeForBox[any]{}))
}

func TestTypeForInterfaces(t *testing.T) {
	type namedReader interface{ Read([]byte) (int, error) }
	type readerAlias = io.Reader

	// Struct field types retain their declared interface types even when nil.
	types := reflect.TypeOf(struct {
		Reader io.Reader
		Any    any
		Named  namedReader
	}{})
	checkTypeFor[io.Reader](t, types.Field(0).Type)
	checkTypeFor[readerAlias](t, types.Field(0).Type)
	checkTypeFor[any](t, types.Field(1).Type)
	checkTypeFor[namedReader](t, types.Field(2).Type)
	checkTypeFor[*io.Reader](t, reflect.TypeOf((*io.Reader)(nil)))
}
