// Package values reads the native MyGo property types in custom drawings
// and computed styles. Named scalar constants need reflection only once,
// when the property is constructed.
package values

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

func constant[T any](value T) func() T { return func() T { return value } }

// Bool returns a getter that tracks v in a reactive scope.
func Bool[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return constant(x)
	case ui.Reader[bool]:
		return x.Get
	case func() bool:
		return x
	default:
		return constant(reflect.ValueOf(v).Bool())
	}
}

// String returns a getter that tracks v in a reactive scope.
func String[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case string:
		return constant(x)
	case ui.Reader[string]:
		return x.Get
	case func() string:
		return x
	default:
		return constant(reflect.ValueOf(v).String())
	}
}

// Float returns a getter that tracks v in a reactive scope.
func Float[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case float64:
		return constant(x)
	case float32:
		return constant(float64(x))
	case int:
		return constant(float64(x))
	case ui.Reader[float64]:
		return x.Get
	case func() float64:
		return x
	default:
		return constant(reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float())
	}
}

// Dynamic reports whether a native property needs a reactive binding.
// A constant scalar can be painted directly without allocating a spring.
func Dynamic[V ui.BoolValue | ui.FloatValue](value V) bool {
	switch any(value).(type) {
	case ui.Reader[bool], func() bool, ui.Reader[float64], func() float64:
		return true
	default:
		return false
	}
}
