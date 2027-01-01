package text

import (
	"reflect"
	"testing"
)

// visit calls f with the name and the value of every text.
func visit(name string, v reflect.Value, f func(name, text string)) {
	switch v.Kind() {
	case reflect.Struct:
		for field, value := range v.Fields() {
			visit(name+"."+field.Name, value, f)
		}
	case reflect.Array:
		for _, value := range v.Seq2() {
			visit(name, value, f)
		}
	default:
		f(name, v.String())
	}
}

func TestNoTextIsEmpty(t *testing.T) {
	visit("English", reflect.ValueOf(English), func(name, text string) {
		if text == "" {
			t.Errorf("%s is empty", name)
		}
	})
}
