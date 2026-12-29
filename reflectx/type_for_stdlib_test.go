//go:build go1.22

package reflectx_test

import (
	"io"
	"reflect"
	"testing"
)

func checkTypeForStdlib[T any](t *testing.T) {
	t.Helper()
	checkTypeFor[T](t, reflect.TypeFor[T]())
}

func TestTypeForStdlibAgreement(t *testing.T) {
	type namedInt int
	type alias = namedInt
	type namedReader interface{ Read([]byte) (int, error) }

	checkTypeForStdlib[int](t)
	checkTypeForStdlib[namedInt](t)
	checkTypeForStdlib[alias](t)
	checkTypeForStdlib[struct{ Value int }](t)
	checkTypeForStdlib[**int](t)
	checkTypeForStdlib[[3]int](t)
	checkTypeForStdlib[[]string](t)
	checkTypeForStdlib[map[string]int](t)
	checkTypeForStdlib[<-chan int](t)
	checkTypeForStdlib[func(string) error](t)
	checkTypeForStdlib[io.Reader](t)
	checkTypeForStdlib[any](t)
	checkTypeForStdlib[namedReader](t)
	checkTypeForStdlib[typeForBox[any]](t)
}
