package pp

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestMapWithNaNKeysPreservesValues(t *testing.T) {
	printer := New()
	printer.SetColoringEnabled(false)
	for _, object := range []interface{}{
		map[float64]string{math.NaN(): "float value"},
		map[complex128]string{complex(math.NaN(), 1): "complex value"},
		map[[1]float64]string{{math.NaN()}: "array value"},
	} {
		got := printer.Sprint(object)
		if !strings.Contains(got, "value") {
			t.Errorf("map values were lost: %s", got)
		}
	}
}

func TestSortMapArrayAndStructKeys(t *testing.T) {
	arrays := sortMap(reflect.ValueOf(map[[2]int]string{{2, 1}: "b", {1, 9}: "a", {1, 2}: "c", {3, 0}: "d"}))
	wantArrays := [][2]int{{1, 2}, {1, 9}, {2, 1}, {3, 0}}
	for i, want := range wantArrays {
		if got := arrays.keys[i].Interface().([2]int); got != want {
			t.Errorf("array key %d = %v, want %v", i, got, want)
		}
	}

	type key struct {
		A int
		b string
	}
	structs := sortMap(reflect.ValueOf(map[key]int{{2, "a"}: 1, {1, "z"}: 2, {1, "a"}: 3}))
	wantStructs := []key{{1, "a"}, {1, "z"}, {2, "a"}}
	for i, want := range wantStructs {
		if got := structs.keys[i].Interface().(key); got != want {
			t.Errorf("struct key %d = %v, want %v", i, got, want)
		}
	}
}
