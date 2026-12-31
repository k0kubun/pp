package pp

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultOutput(t *testing.T) {
	testOutput := new(bytes.Buffer)
	init := GetDefaultOutput()
	SetDefaultOutput(testOutput)
	if GetDefaultOutput() != testOutput {
		t.Errorf("failed to SetOutput")
	}
	if len(testOutput.String()) != 0 {
		t.Errorf("testOutput should be initialized")
	}
	Print("abcde")
	if len(testOutput.String()) == 0 {
		t.Errorf("Expected Print output to testOutput, testOutput is %s", testOutput.String())
	}
	if init == GetDefaultOutput() {
		t.Errorf("it should be changed DefaultOutput")
	}
	ResetDefaultOutput()
	if init != GetDefaultOutput() {
		t.Errorf("it should be reset to initial default output")
	}
}

func TestColorScheme(t *testing.T) {
	SetColorScheme(ColorScheme{})

	if Default.currentScheme.FieldName == 0 {
		t.FailNow()
	}
}

func TestErrorf(t *testing.T) {
	pp := New()
	pp.SetColoringEnabled(false)
	if got, want := pp.Errorf("value: %v", 42).Error(), "value: 42"; got != want {
		t.Errorf("Errorf() = %q, want %q", got, want)
	}

	pp.SetColoringEnabled(true)
	if got, want := pp.Errorf("value: %v", 42).Error(), pp.Sprintf("value: %v", 42); got != want {
		t.Errorf("Errorf() = %q, want %q", got, want)
	}
}

func TestWithLineInfo(t *testing.T) {
	outputWithoutLineInfo := new(bytes.Buffer)
	SetDefaultOutput(outputWithoutLineInfo)
	Print("abcde")

	outputWithLineInfo := new(bytes.Buffer)
	SetDefaultOutput(outputWithLineInfo)
	WithLineInfo = true
	Print("abcde")

	ResetDefaultOutput()

	if bytes.Equal(outputWithLineInfo.Bytes(), outputWithoutLineInfo.Bytes()) {
		t.Errorf("outputWithLineInfo should not have the same contents than outputWithoutLineInfo")
	}
}

func TestWithLineInfoBackwardsCompatible(t *testing.T) {
	// Test that the global accessible field `WithLineInfo` does not mutate other instances

	outputWithLineInfo := new(bytes.Buffer)
	SetDefaultOutput(outputWithLineInfo)
	WithLineInfo = true
	Print("abcde")

	outputWithoutLineInfo := new(bytes.Buffer)
	pp := New()
	pp.SetOutput(outputWithoutLineInfo)
	pp.Print("abcde")

	if bytes.Equal(outputWithLineInfo.Bytes(), outputWithoutLineInfo.Bytes()) {
		t.Errorf("outputWithLineInfo should not have the same contents than outputWithoutLineInfo")
	}

	ResetDefaultOutput()
}

func TestIndexedFormatsWithLineInfo(t *testing.T) {
	printer := New()
	printer.SetColoringEnabled(false)
	const format = "%[2]s %[1]s %[2]s %%"
	const body = "22 11 22 %"
	if got := printer.Sprintf(format, 11, 22); got != body {
		t.Errorf("Sprintf() without line info = %q, want %q", got, body)
	}

	printer.WithLineInfo = true

	_, file, line, _ := runtime.Caller(0)
	got := printer.Sprintf(format, 11, 22)
	want := fmt.Sprintf("%s:%d\n%s", file, line+1, body)
	if got != want {
		t.Errorf("Sprintf() = %q, want %q", got, want)
	}

	var output bytes.Buffer
	printer.SetOutput(&output)
	_, _, line, _ = runtime.Caller(0)
	n, err := printer.Printf(format, 11, 22)
	want = fmt.Sprintf("%s:%d\n%s", file, line+1, body)
	if got := output.String(); err != nil || n != len(want) || got != want {
		t.Errorf("Printf() wrote %q (%d bytes, error %v), want %q", got, n, err, want)
	}

	output.Reset()
	_, _, line, _ = runtime.Caller(0)
	n, err = printer.Fprintf(&output, format, 11, 22)
	want = fmt.Sprintf("%s:%d\n%s", file, line+1, body)
	if got := output.String(); err != nil || n != len(want) || got != want {
		t.Errorf("Fprintf() wrote %q (%d bytes, error %v), want %q", got, n, err, want)
	}

	_, _, line, _ = runtime.Caller(0)
	got = printer.Errorf(format, 11, 22).Error()
	want = fmt.Sprintf("%s:%d\n%s", file, line+1, body)
	if got != want {
		t.Errorf("Errorf() = %q, want %q", got, want)
	}
}

func TestStructPrintingWithTags(t *testing.T) {
	type Foo struct {
		IgnoreMe     interface{} `pp:"-"`
		ChangeMyName string      `pp:"NewName"`
		OmitIfEmpty  string      `pp:",omitempty"`
		Full         string      `pp:"full,omitempty"`
	}

	testCases := []struct {
		name               string
		foo                Foo
		omitIfEmptyOmitted bool
		fullOmitted        bool
	}{
		{
			name: "all set",
			foo: Foo{
				IgnoreMe:     "i'm a secret",
				ChangeMyName: "i'm an alias",
				OmitIfEmpty:  "i'm not empty",
				Full:         "hello",
			},
			omitIfEmptyOmitted: false,
			fullOmitted:        false,
		},
		{
			name: "omit if empty not set",
			foo: Foo{
				IgnoreMe:     "i'm a secret",
				ChangeMyName: "i'm an alias",
				OmitIfEmpty:  "",
				Full:         "hello",
			},
			omitIfEmptyOmitted: true,
			fullOmitted:        false,
		},
		{
			name: "both omitted",
			foo: Foo{
				IgnoreMe:     "i'm a secret",
				ChangeMyName: "i'm an alias",
				OmitIfEmpty:  "",
				Full:         "",
			},
			omitIfEmptyOmitted: true,
			fullOmitted:        true,
		},
		{
			name:               "zero",
			foo:                Foo{},
			omitIfEmptyOmitted: true,
			fullOmitted:        true,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			output := new(bytes.Buffer)
			pp := New()
			pp.SetOutput(output)

			pp.Print(tc.foo)

			result := output.String()

			if strings.Contains(result, "IgnoreMe") {
				t.Error("result should not contain IgnoreMe")
			}

			if strings.Contains(result, "OmitIfEmpty") && tc.omitIfEmptyOmitted {
				t.Error("result should not contain OmitIfEmpty")
			} else if !strings.Contains(result, "OmitIfEmpty") && !tc.omitIfEmptyOmitted {
				t.Error("result should contain OmitIfEmpty")
			}

			// field Full is renamed to full by the tag
			if strings.Contains(result, "full") && tc.fullOmitted {
				t.Error("result should not contain full")
			} else if !strings.Contains(result, "full") && !tc.fullOmitted {
				t.Error("result should contain full")
			}
		})
	}

}

func TestStructPrintingWithOmitEmpty(t *testing.T) {
	type Bar struct {
		StringField string
		IntField    int
	}

	type Foo struct {
		StringField string
		StringPtr   *string

		StructField    Bar
		StructPtr      *Bar
		InterfactField interface{}
	}

	stringVal := "foo"

	testCases := []struct {
		name               string
		foo                Foo
		omitIfEmptyOmitted bool
		fullOmitted        bool
		depth              int
		want               string
	}{
		{
			name: "set",
			foo: Foo{
				StringField: "foo",
				StringPtr:   &stringVal,
				StructField: Bar{
					StringField: "baz",
				},
				StructPtr: &Bar{
					StringField: "foobar",
				},
				InterfactField: &Bar{StringField: "fizzbuzz"},
			},
			want: "pp.Foo{\n  StringField: \"foo\",\n  StringPtr:   &\"foo\",\n  StructField: pp.Bar{\n    StringField: \"baz\",\n  },\n  StructPtr: &pp.Bar{\n    StringField: \"foobar\",\n  },\n  InterfactField: &pp.Bar{\n    StringField: \"fizzbuzz\",\n  },\n}",
		},
		{
			name: "zero",
			foo:  Foo{},
			want: "pp.Foo{}",
		},
		{
			name: "depth",
			foo: Foo{
				StringField: "foo",
				StringPtr:   &stringVal,
				StructField: Bar{
					StringField: "baz",
				},
				StructPtr: &Bar{
					StringField: "foobar",
				},
				InterfactField: &Bar{StringField: "fizzbuzz"},
			},
			depth: 1,
			want:  "pp.Foo{\n  StringField: \"foo\",\n  StringPtr:   &\"foo\",\n  StructField: pp.Bar{\n  },\n  StructPtr: &pp.Bar{\n  },\n  InterfactField: &pp.Bar{\n  },\n}",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			output := new(bytes.Buffer)
			pp := New()
			pp.SetOutput(output)
			pp.SetColoringEnabled(false)
			pp.SetOmitEmpty(true)
			if tc.depth != 0 {
				pp.SetMaxDepth(tc.depth)
			}

			pp.Print(tc.foo)

			result := output.String()

			if result != tc.want {
				t.Errorf("result differ, want: %q, got: %q", tc.want, result)
			}
		})
	}

}

func TestOmitEmptyNegativeZero(t *testing.T) {
	type Sample struct {
		Offset float64
		Gain   complex128 `pp:",omitempty"`
	}
	negZero := math.Copysign(0, -1)
	pp := New()
	pp.SetColoringEnabled(false)

	got := pp.Sprint(Sample{Offset: 1, Gain: complex(0, negZero)})
	if want := "pp.Sample{\n  Offset: 1.000000,\n}"; got != want {
		t.Errorf("with omitempty tag: got %q, want %q", got, want)
	}
	pp.SetOmitEmpty(true)
	if got, want := pp.Sprint(Sample{Offset: negZero}), "pp.Sample{}"; got != want {
		t.Errorf("with SetOmitEmpty: got %q, want %q", got, want)
	}
}

func TestLineInfoPointsAtCaller(t *testing.T) {
	out := new(bytes.Buffer)
	defer func(w io.Writer, enabled bool) {
		SetDefaultOutput(w)
		WithLineInfo = enabled
	}(GetDefaultOutput(), WithLineInfo)
	SetDefaultOutput(out)
	WithLineInfo = true
	p := New()
	p.SetOutput(out)
	p.WithLineInfo = true
	println := p.Println

	// here() records the line above it, where the call under test is.
	var got, want string
	here := func() {
		_, file, line, _ := runtime.Caller(1)
		want = fmt.Sprintf("%s:%d\n", file, line-1)
		got += out.String()
		out.Reset()
	}
	check := func(name string) {
		if !strings.Contains(got, want) {
			t.Errorf("%s: want caller %q, got %q", name, want, got)
		}
		got = ""
	}

	Print(1)
	here()
	check("Print")
	Println(1)
	here()
	check("Println")
	Printf("%s", 1)
	here()
	check("Printf")
	got = Sprint(1)
	here()
	check("Sprint")
	got = Sprintf("%s", 1)
	here()
	check("Sprintf")
	got = Sprintln(1)
	here()
	check("Sprintln")
	Fprint(out, 1)
	here()
	check("Fprint")
	Fprintf(out, "%s", 1)
	here()
	check("Fprintf")
	Fprintln(out, 1)
	here()
	check("Fprintln")
	got = Errorf("%s", 1).Error()
	here()
	check("Errorf")

	Default.Println(1)
	here()
	check("Default.Println")
	Default.Printf("%s", 1)
	here()
	check("Default.Printf")
	p.Println(1)
	here()
	check("New().Println")
	p.Printf("%s", 1)
	here()
	check("New().Printf")
	got = p.Sprint(1)
	here()
	check("New().Sprint")
	println(1)
	here()
	check("method value")
}
