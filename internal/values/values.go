// Package values reads the native MyGo property types in custom drawings
// and computed styles. Named scalar constants need reflection only once,
// when the property is constructed.
package values

import (
	"reflect"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func constant[T any](value T) func() T { return func() T { return value } }

// IntValue is what an integer property takes: an int, a getter function, or a
// Signal, Memo, or Async of int.
type IntValue interface {
	~int | func() int | *ui.Signal[int] | *ui.Memo[int] | *ui.Async[int]
}

// Float32Value is what a DIP dimension property takes: a float32/float64/int
// constant, or a getter/Signal/Memo/Async of float32 or float64.
type Float32Value interface {
	~float32 | ~float64 | ~int |
		func() float32 | *ui.Signal[float32] | *ui.Memo[float32] | *ui.Async[float32] |
		func() float64 | *ui.Signal[float64] | *ui.Memo[float64] | *ui.Async[float64]
}

// EdgesValue is what an edges/insets property takes: a style.Edges value,
// a getter function, or a Signal, Memo, or Async of style.Edges.
type EdgesValue interface {
	sty.Edges | func() sty.Edges | *ui.Signal[sty.Edges] | *ui.Memo[sty.Edges] | *ui.Async[sty.Edges]
}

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

// Int returns a getter that tracks v in a reactive scope.
func Int[V IntValue](v V) func() int {
	switch x := any(v).(type) {
	case int:
		return constant(x)
	case ui.Reader[int]:
		return x.Get
	case func() int:
		return x
	default:
		return constant(int(reflect.ValueOf(v).Int()))
	}
}

// Float32 returns a getter that tracks v as a float32 in a reactive scope.
func Float32[V Float32Value](v V) func() float32 {
	switch x := any(v).(type) {
	case float32:
		return constant(x)
	case float64:
		return constant(float32(x))
	case int:
		return constant(float32(x))
	case ui.Reader[float32]:
		return x.Get
	case func() float32:
		return x
	case ui.Reader[float64]:
		return func() float32 { return float32(x.Get()) }
	case func() float64:
		return func() float32 { return float32(x()) }
	default:
		return constant(float32(reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()))
	}
}

// List returns a getter that tracks a ui.ListValue[T] in a reactive scope.
func List[T any, V ui.ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return constant(x)
	case ui.Reader[[]T]:
		return x.Get
	case func() []T:
		return x
	default:
		return constant[[]T](nil)
	}
}

// Skin returns a getter that tracks a theme.SkinValue in a reactive scope.
func Skin[V theme.SkinValue](v V) func() theme.Skin {
	switch x := any(v).(type) {
	case theme.Skin:
		return constant(x)
	case ui.Reader[theme.Skin]:
		return x.Get
	case func() theme.Skin:
		return x
	default:
		return constant(theme.SkinDefault)
	}
}

// BoolSkin maps a reactive boolean option (such as Solid, Liquid, or Lens)
// onto a reactive theme.Skin getter.
func BoolSkin[V ui.BoolValue](v V, onTrue, onFalse theme.Skin) func() theme.Skin {
	read := Bool(v)
	return func() theme.Skin {
		if read() {
			return onTrue
		}
		return onFalse
	}
}

// Edges returns a getter that tracks an EdgesValue in a reactive scope.
func Edges[V EdgesValue](v V) func() sty.Edges {
	switch x := any(v).(type) {
	case sty.Edges:
		return constant(x)
	case ui.Reader[sty.Edges]:
		return x.Get
	case func() sty.Edges:
		return x
	default:
		return constant(sty.Edges{})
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

// Highlight reads either the typed mode or a string-backed preference.
// Unknown settings follow the skin, just like an omitted option.
func Highlight[V theme.HighlightValue](v V) func() theme.HighlightMode {
	var read func() theme.HighlightMode
	switch x := any(v).(type) {
	case ui.Reader[theme.HighlightMode]:
		read = x.Get
	case func() theme.HighlightMode:
		read = x
	case ui.Reader[string]:
		read = func() theme.HighlightMode { return theme.HighlightMode(x.Get()) }
	case func() string:
		read = func() theme.HighlightMode { return theme.HighlightMode(x()) }
	default:
		read = constant(theme.HighlightMode(reflect.ValueOf(v).String()))
	}
	return func() theme.HighlightMode {
		switch mode := read(); mode {
		case theme.HighlightFlat, theme.HighlightGlass:
			return mode
		default:
			return theme.HighlightDefault
		}
	}
}

// RestingHighlight keeps the existing Solid and custom treatments when no
// override is supplied. Built-in glass containers own the backdrop by default.
func RestingHighlight(read func() theme.HighlightMode, glassSkin bool) theme.HighlightMode {
	if read != nil {
		if mode := read(); mode != theme.HighlightDefault {
			return mode
		}
	}
	if glassSkin {
		return theme.HighlightFlat
	}
	return theme.HighlightDefault
}
