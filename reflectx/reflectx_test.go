package reflectx_test

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/zhunkoff/go-ext/reflectx"
)

type testError struct{}

func (*testError) Error() string {
	panic("Error must not be called")
}

type testSlice []int

func (testSlice) IsNil() bool {
	panic("IsNil method must not be called")
}

func TestIsNilNilCapableValues(t *testing.T) {
	type namedPointer *int
	type namedChannel chan int
	type namedFunction func()
	type namedMap map[string]int
	type namedUnsafePointer unsafe.Pointer

	var nilInterface any
	var nilError error
	var nilPointer *int
	var typedNil any = nilPointer
	var typedNilError error = (*testError)(nil)
	var nonNilError error = &testError{}
	var typedNilSlice interface{ IsNil() bool } = testSlice(nil)
	var nonNilSlice interface{ IsNil() bool } = testSlice{}
	var number int
	channel := make(chan int)
	function := func() { panic("function must not be called") }
	unsafePtr := unsafe.Pointer(&number)

	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{"nil literal", nil, true},
		{"nil interface", nilInterface, true},
		{"nil error interface", nilError, true},
		{"nil pointer", nilPointer, true},
		{"nil channel", (chan int)(nil), true},
		{"nil receive-only channel", (<-chan int)(nil), true},
		{"nil send-only channel", (chan<- int)(nil), true},
		{"nil function", (func())(nil), true},
		{"nil map", map[string]int(nil), true},
		{"nil slice", []int(nil), true},
		{"nil unsafe pointer", unsafe.Pointer(nil), true},
		{"nil named pointer", namedPointer(nil), true},
		{"nil named channel", namedChannel(nil), true},
		{"nil named function", namedFunction(nil), true},
		{"nil named map", namedMap(nil), true},
		{"nil named slice", testSlice(nil), true},
		{"nil named unsafe pointer", namedUnsafePointer(nil), true},
		{"interface with typed nil", typedNil, true},
		{"error interface with typed nil", typedNilError, true},
		{"custom interface with typed nil slice", typedNilSlice, true},
		{"non-nil pointer to zero", &number, false},
		{"non-nil pointer to nil pointer", &nilPointer, false},
		{"non-nil pointer to nil interface", &nilInterface, false},
		{"non-nil channel", channel, false},
		{"non-nil receive-only channel", (<-chan int)(channel), false},
		{"non-nil send-only channel", (chan<- int)(channel), false},
		{"non-nil function", function, false},
		{"empty map literal", map[string]int{}, false},
		{"allocated empty map", make(map[string]int), false},
		{"non-empty map", map[string]int{"a": 1}, false},
		{"empty slice literal", []int{}, false},
		{"allocated empty slice", make([]int, 0), false},
		{"empty slice with capacity", make([]int, 0, 1), false},
		{"non-empty slice", []int{1}, false},
		{"non-nil unsafe pointer", unsafePtr, false},
		{"non-nil named pointer", namedPointer(&number), false},
		{"non-nil named channel", namedChannel(channel), false},
		{"non-nil named function", namedFunction(function), false},
		{"non-nil named map", namedMap{}, false},
		{"non-nil named slice", testSlice{}, false},
		{"non-nil named unsafe pointer", namedUnsafePointer(unsafePtr), false},
		{"non-nil error interface", nonNilError, false},
		{"custom interface with non-nil slice", nonNilSlice, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := reflectx.IsNil(tt.value); got != tt.want {
				t.Errorf("IsNil(%T) = %t, want %t", tt.value, got, tt.want)
			}
		})
	}
}

func TestIsNilOtherValues(t *testing.T) {
	type namedInt int
	type record struct{ Value int }
	var nonNilInterface any = 0

	tests := []struct {
		name  string
		value any
	}{
		{"false", false},
		{"true", true},
		{"zero int", int(0)},
		{"non-zero int", int(-1)},
		{"zero int8", int8(0)},
		{"non-zero int8", int8(-1)},
		{"zero int16", int16(0)},
		{"non-zero int16", int16(-1)},
		{"zero int32", int32(0)},
		{"non-zero int32", int32(-1)},
		{"zero int64", int64(0)},
		{"non-zero int64", int64(-1)},
		{"zero uint", uint(0)},
		{"non-zero uint", uint(1)},
		{"zero uint8", uint8(0)},
		{"non-zero uint8", uint8(1)},
		{"zero uint16", uint16(0)},
		{"non-zero uint16", uint16(1)},
		{"zero uint32", uint32(0)},
		{"non-zero uint32", uint32(1)},
		{"zero uint64", uint64(0)},
		{"non-zero uint64", uint64(1)},
		{"zero uintptr", uintptr(0)},
		{"non-zero uintptr", uintptr(1)},
		{"zero named int", namedInt(0)},
		{"non-zero named int", namedInt(1)},
		{"zero float32", float32(0)},
		{"non-zero float32", float32(1.25)},
		{"zero float64", float64(0)},
		{"non-zero float64", float64(1.25)},
		{"zero complex64", complex64(0)},
		{"non-zero complex64", complex64(1 + 2i)},
		{"zero complex128", complex128(0)},
		{"non-zero complex128", complex128(1 + 2i)},
		{"empty string", ""},
		{"non-empty string", "hello"},
		{"empty array", [0]int{}},
		{"zero array", [2]int{}},
		{"non-zero array", [2]int{1, 2}},
		{"array with nil pointers", [2]*int{}},
		{"empty struct", struct{}{}},
		{"zero struct", record{}},
		{"non-zero struct", record{Value: 1}},
		{"struct with nil field", struct{ Value []int }{}},
		{"non-nil interface", nonNilInterface},
		{"zero reflect.Value", reflect.Value{}},
		{"reflect.Value containing nil", reflect.ValueOf((*int)(nil))},
		{"reflect.Value containing non-nil", reflect.ValueOf(1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if reflectx.IsNil(tt.value) {
				t.Errorf("IsNil(%T) = true, want false", tt.value)
			}
		})
	}
}
