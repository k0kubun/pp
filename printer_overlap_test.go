package pp

import (
	"strings"
	"testing"
)

func TestPrintOverlappingReferences(t *testing.T) {
	printer := New()
	printer.SetColoringEnabled(false)

	type holder struct {
		Value int
		Field *int
	}
	value := &holder{Value: 42}
	value.Field = &value.Value
	if got := printer.Sprint(value); !strings.Contains(got, "&42") {
		t.Errorf("pointer to first field was omitted: %s", got)
	}

	backing := []int{1, 2}
	if got := printer.Sprint([][]int{backing[:1], backing[:2]}); !strings.Contains(got, "2,") || strings.Contains(got, "{...}") {
		t.Errorf("longer slice with the same start was omitted: %s", got)
	}

	cyclic := make([]interface{}, 2)
	cyclic[0] = 42
	cyclic[1] = cyclic[:1]
	if got := printer.Sprint(cyclic); strings.Count(got, "42") != 2 || strings.Contains(got, "{...}") {
		t.Errorf("shorter slice inside backing array was omitted: %s", got)
	}

	cyclic[1] = cyclic
	if got := printer.Sprint(cyclic); !strings.Contains(got, "{...}") {
		t.Errorf("recursive slice was not folded: %s", got)
	}
}

func TestPrintSharedReferences(t *testing.T) {
	printer := New()
	printer.SetColoringEnabled(false)

	shared := &struct{ Value int }{Value: 42}
	got := printer.Sprint([]any{shared, shared})
	if strings.Contains(got, "{...}") || strings.Count(got, "42") != 2 {
		t.Errorf("shared pointer was folded on second use: %s", got)
	}

	m := map[string]int{"answer": 42}
	got = printer.Sprint([]any{m, m})
	if strings.Contains(got, "{...}") || strings.Count(got, "42") != 2 {
		t.Errorf("shared map was folded on second use: %s", got)
	}

	s := []int{42}
	got = printer.Sprint([]any{s, s})
	if strings.Contains(got, "{...}") || strings.Count(got, "42") != 2 {
		t.Errorf("shared slice was folded on second use: %s", got)
	}
}
