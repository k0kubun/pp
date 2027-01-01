package pp

import (
	"bytes"
	"fmt"
	"math/big"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
	"unsafe"
)

type testCase struct {
	object interface{}
	expect string
}

type Foo struct {
	Bar       int
	Hoge      string
	Hello     map[string]string
	HogeHoges []HogeHoge
}

type FooPri struct {
	Public  string
	private string
}

type Piyo struct {
	Field1 map[string]string
	F2     *Foo
	Fie3   int
}

type HogeHoge struct {
	Hell  string
	World int
	A     interface{}
}

type EmptyStruct struct {
}

type User struct {
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	deletedAt time.Time
}

type LargeBuffer struct {
	Buf [1025]byte
}

type Private struct {
	b bool
	i int
	u uint
	f float32
	c complex128
}

type Circular struct {
	C *Circular
}

var c Circular = Circular{}
var nilSlice []int
var nilMap map[int]int
var nilFunc func(int) error

func init() {
	c.C = &c
}

var (
	testCases = []testCase{
		{nil, "[cyan][bold]nil"},
		{nilSlice, "[][green]int[reset]([cyan][bold]nil[reset])"},
		{nilMap, "[green]map[int]int[reset]([cyan][bold]nil[reset])"},
		{map[int]int{}, "[green]map[int]int[reset]{}"},
		{nilFunc, "([green]func(int) error[reset])([cyan][bold]nil[reset])"},
		{true, "[cyan][bold]true"},
		{false, "[cyan][bold]false"},
		{int(4), "[blue][bold]4"},
		{int8(8), "[blue][bold]8"},
		{int16(16), "[blue][bold]16"},
		{int32(32), "[blue][bold]32"},
		{int64(64), "[blue][bold]64"},
		{uint(4), "[blue][bold]4"},
		{uint8(8), "[blue][bold]8"},
		{uint16(16), "[blue][bold]16"},
		{uint32(32), "[blue][bold]32"},
		{uint64(64), "[blue][bold]64"},
		{uintptr(128), "[blue][bold]128"},
		{float32(2.23), "[magenta][bold]2.230000"},
		{float64(3.14), "[magenta][bold]3.140000"},
		{complex64(complex(3, -4)), "[blue][bold](3-4i)"},
		{complex128(complex(5, 6)), "[blue][bold](5+6i)"},
		{complex64(0.1 - 0.2i), "[blue][bold](0.1-0.2i)"},
		{complex128(0.1000000001 - 0.2000000002i), "[blue][bold](0.1000000001-0.2000000002i)"},
		{"string", `[red][bold]"[reset][red]string[reset][red][bold]"`},
		{
			[]int{42, -7}, `
			[][green]int[reset]{
			  [blue][bold]42[reset],
			  [blue][bold]-7[reset],
			}
			`,
		},
		{[]string{}, "[][green]string[reset]{}"},
		{EmptyStruct{}, "pp.[green]EmptyStruct[reset]{}"},
		{
			[]*Piyo{nil, nil}, `
			[]*pp.[green]Piyo[reset]{
			  (*pp.[green]Piyo[reset])([cyan][bold]nil[reset]),
			  (*pp.[green]Piyo[reset])([cyan][bold]nil[reset]),
			}
			`,
		},
		{
			&c, `
				&pp.[green]Circular[reset]{
				  [yellow]C[reset]: &pp.[green]Circular[reset]{...},
				}
			`,
		},
		{"日本\t語\x00", `[red][bold]"[reset][red]日本[reset][magenta][bold]\t[reset][red]語[reset][magenta][bold]\x00[reset][red][bold]"`},
		{
			time.Date(2015, time.February, 14, 22, 15, 0, 0, time.UTC),
			"[blue][bold]2015[reset]-[blue][bold]02[reset]-[blue][bold]14[reset] [blue][bold]22[reset]:[blue][bold]15[reset]:[blue][bold]00[reset] [blue][bold]UTC[reset]",
		},
		{
			time.Date(2015, time.February, 14, 22, 15, 0, 0, time.FixedZone("", 9*60*60)),
			"[blue][bold]2015[reset]-[blue][bold]02[reset]-[blue][bold]14[reset] [blue][bold]22[reset]:[blue][bold]15[reset]:[blue][bold]00[reset] [blue][bold]+0900[reset]",
		},
		{
			time.Date(2015, time.February, 14, 22, 15, 0, 0, time.FixedZone("", -(3*60*60+30*60))),
			"[blue][bold]2015[reset]-[blue][bold]02[reset]-[blue][bold]14[reset] [blue][bold]22[reset]:[blue][bold]15[reset]:[blue][bold]00[reset] [blue][bold]-0330[reset]",
		},
		{
			LargeBuffer{}, `
			pp.[green]LargeBuffer[reset]{
			  [yellow]Buf[reset]: [[blue]1025[reset]][green]uint8[reset]{...},
			}
			`,
		},
		{
			[]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, `
			[][green]uint8[reset]{
			  [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset], [blue][bold]4[reset], [blue][bold]5[reset], [blue][bold]6[reset], [blue][bold]7[reset], [blue][bold]8[reset], [blue][bold]9[reset], [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset], [blue][bold]4[reset], [blue][bold]5[reset],
			  [blue][bold]6[reset], [blue][bold]7[reset], [blue][bold]8[reset], [blue][bold]9[reset],
			}
			`,
		},
		{
			[]uint16{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, `
			[][green]uint16[reset]{
			  [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset], [blue][bold]4[reset], [blue][bold]5[reset], [blue][bold]6[reset], [blue][bold]7[reset],
			  [blue][bold]8[reset], [blue][bold]9[reset], [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset], [blue][bold]4[reset], [blue][bold]5[reset],
			  [blue][bold]6[reset], [blue][bold]7[reset], [blue][bold]8[reset], [blue][bold]9[reset],
			}
			`,
		},
		{
			[]uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, `
			[][green]uint32[reset]{
			  [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset], [blue][bold]4[reset], [blue][bold]5[reset], [blue][bold]6[reset], [blue][bold]7[reset],
			  [blue][bold]8[reset], [blue][bold]9[reset], [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset], [blue][bold]4[reset], [blue][bold]5[reset],
			  [blue][bold]6[reset], [blue][bold]7[reset], [blue][bold]8[reset], [blue][bold]9[reset],
			}
			`,
		},
		{
			[]uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0}, `
			[][green]uint64[reset]{
			  [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset], [blue][bold]3[reset],
			  [blue][bold]4[reset], [blue][bold]5[reset], [blue][bold]6[reset], [blue][bold]7[reset],
			  [blue][bold]8[reset], [blue][bold]9[reset], [blue][bold]0[reset],
			}
			`,
		},
		{
			[][]byte{{0, 1, 2}, {3, 4}, {255}}, `
			[][green][]uint8[reset]{
			  [][green]uint8[reset]{
			    [blue][bold]0[reset], [blue][bold]1[reset], [blue][bold]2[reset],
			  },
			  [][green]uint8[reset]{
			    [blue][bold]3[reset], [blue][bold]4[reset],
			  },
			  [][green]uint8[reset]{
			    [blue][bold]255[reset],
			  },
			}
			`,
		},
		{
			[][2]int{{1, 2}}, `
			[][[blue]2[reset]][green]int[reset]{
			  [[blue]2[reset]][green]int[reset]{
			    [blue][bold]1[reset],
			    [blue][bold]2[reset],
			  },
			}
			`,
		},
		{
			map[string]interface{}{"foo": 10, "bar": map[int]int{20: 30}}, `
			[green]map[string]interface {}[reset]{
			  [red][bold]"[reset][red]bar[reset][red][bold]"[reset]: [green]map[int]int[reset]{
			    [blue][bold]20[reset]: [blue][bold]30[reset],
			  },
			  [red][bold]"[reset][red]foo[reset][red][bold]"[reset]: [blue][bold]10[reset],
			}
			`,
		},
	}

	arr [3]int
	tm  = time.Date(2015, time.January, 2, 0, 0, 0, 0, time.UTC)

	bigInt, _      = new(big.Int).SetString("-908f8474ea971baf", 16)
	bigFloat, _, _ = big.ParseFloat("3.1415926535897932384626433832795028", 10, 10, big.ToZero)

	checkCases = []interface{}{
		Private{b: false, i: 1, u: 2, f: 2.22, c: complex(5, 6)},
		map[string]int{"hell": 23, "world": 34},
		map[string]map[string]string{"s1": map[string]string{"v1": "m1", "va1": "me1"}, "si2": map[string]string{"v2": "m2"}},
		Foo{Bar: 1, Hoge: "a", Hello: map[string]string{"hel": "world", "a": "b"}, HogeHoges: []HogeHoge{HogeHoge{Hell: "a", World: 1}, HogeHoge{Hell: "bbb", World: 100}}},
		arr,
		[]string{"aaa", "bbb", "ccc"},
		make(chan bool, 10),
		func(a string, b float32) int { return 0 },
		&HogeHoge{},
		&Piyo{Field1: map[string]string{"a": "b", "cc": "dd"}, F2: &Foo{}, Fie3: 128},
		[]interface{}{1, 3},
		interface{}(1),
		HogeHoge{A: "test"},
		FooPri{Public: "hello", private: "world"},
		new(regexp.Regexp),
		unsafe.Pointer(new(regexp.Regexp)),
		"日本\t語\n\000\U00101234a",
		bigInt,
		bigFloat,
		&tm,
		&User{Name: "k0kubun", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), deletedAt: time.Now().UTC()},
	}
)

func TestFormat(t *testing.T) {
	processTestCases(t, Default, testCases)
}

func TestNilFuncInsideStruct(t *testing.T) {
	type holder struct {
		Nil func()
		Set func()
	}

	printer := New()
	printer.SetColoringEnabled(false)
	got := printer.Sprint(holder{Set: func() {}})
	want := "pp.holder{\n" +
		"  Nil: (func())(nil),\n" +
		"  Set: func() {...},\n" +
		"}"
	if got != want {
		t.Errorf("Sprint() =\n%s\nwant\n%s", got, want)
	}
}

func TestNilMapInsideStruct(t *testing.T) {
	type holder struct {
		NilMap   map[string]int
		EmptyMap map[string]int
	}

	printer := New()
	printer.SetColoringEnabled(false)
	got := printer.Sprint(holder{EmptyMap: map[string]int{}})
	want := "pp.holder{\n" +
		"  NilMap:   map[string]int(nil),\n" +
		"  EmptyMap: map[string]int{},\n" +
		"}"
	if got != want {
		t.Errorf("Sprint() =\n%s\nwant\n%s", got, want)
	}
}

func TestNestedRenderingPreservesAlignmentAndEscapesTabs(t *testing.T) {
	type inner struct {
		Short  string
		Longer string
	}
	type outer struct {
		Value inner
		Tail  string
	}

	value := outer{
		Value: inner{
			Short:  "x",
			Longer: "contains\ttab",
		},
		Tail: "done",
	}
	withoutColor := "pp.outer{\n" +
		"  Value: pp.inner{\n" +
		"    Short:  \"x\",\n" +
		"    Longer: \"contains\\ttab\",\n" +
		"  },\n" +
		"  Tail: \"done\",\n" +
		"}"
	tests := []struct {
		name            string
		coloringEnabled bool
		want            string
	}{
		{
			name:            "without_color",
			coloringEnabled: false,
			want:            withoutColor,
		},
		{
			name:            "with_color",
			coloringEnabled: true,
			want: colorString("pp.[green]outer[reset]{\n" +
				"  [yellow]Value[reset]: pp.[green]inner[reset]{\n" +
				"    [yellow]Short[reset]:  [red][bold]\"[reset][red]x[reset][red][bold]\"[reset],\n" +
				"    [yellow]Longer[reset]: [red][bold]\"[reset][red]contains[reset][magenta][bold]\\t[reset][red]tab[reset][red][bold]\"[reset],\n" +
				"  },\n" +
				"  [yellow]Tail[reset]: [red][bold]\"[reset][red]done[reset][red][bold]\"[reset],\n" +
				"}"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			printer := New()
			printer.SetColoringEnabled(test.coloringEnabled)
			got := printer.Sprint(value)

			if got != test.want {
				t.Errorf("Sprint() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestThousands(t *testing.T) {
	thousandsTestCases := []testCase{
		{int(4), "[blue][bold]4"},
		{int(4000), "[blue][bold]4,000"},
		{uint(1000), "[blue][bold]1,000"},
		{uint16(16000), "[blue][bold]16,000"},
		{uint32(32000), "[blue][bold]32,000"},
		{uint64(64000), "[blue][bold]64,000"},
		{float64(3000.14), "[magenta][bold]3,000.140000"},
	}

	thousandsPrinter := newPrettyPrinter()
	thousandsPrinter.SetThousandsSeparator(true)
	thousandsPrinter.SetDecimalUint(true)

	processTestCases(t, thousandsPrinter, thousandsTestCases)
}

func processTestCases(t *testing.T, printer *PrettyPrinter, cases []testCase) {
	for _, test := range cases {
		actual := fmt.Sprintf("%s", printer.format(test.object))

		trimmed := strings.Replace(test.expect, "\t", "", -1)
		trimmed = strings.TrimPrefix(trimmed, "\n")
		trimmed = strings.TrimSuffix(trimmed, "\n")
		expect := colorString(trimmed)
		if expect != actual {
			v := reflect.ValueOf(test.object)
			t.Errorf("\nTestCase: %#v\nType: %s\nExpect: %# v\nActual: %# v\n", test.object, v.Kind(), expect, actual)
			return
		}
		logResult(t, test.object, actual)
	}

	for _, object := range checkCases {
		actual := fmt.Sprintf("%s", printer.format(object))
		logResult(t, object, actual)
	}
}

func logResult(t *testing.T, object interface{}, actual string) {
	if isMultiLine(actual) {
		t.Logf("%#v =>\n%s\n", object, actual)
	} else {
		t.Logf("%#v => %s\n", object, actual)
	}
}

func isMultiLine(text string) bool {
	return strings.Contains(text, "\n")
}

func colorString(text string) string {
	buf := new(bytes.Buffer)
	colored := false

	lastMatch := []int{0, 0}
	for _, match := range colorRe.FindAllStringIndex(text, -1) {
		buf.WriteString(text[lastMatch[1]:match[0]])
		lastMatch = match

		var colorText string
		color := text[lastMatch[0]+1 : lastMatch[1]-1]
		if code, ok := colors[color]; ok {
			colored = (color != "reset")
			colorText = fmt.Sprintf("\033[%sm", code)
		} else {
			colorText = text[lastMatch[0]:lastMatch[1]]
		}
		buf.WriteString(colorText)
	}
	buf.WriteString(text[lastMatch[1]:])

	if colored {
		buf.WriteString("\033[0m")
	}
	return buf.String()
}

var (
	colorRe = regexp.MustCompile(`(?i)\[[a-z0-9_-]+\]`)
	colors  = map[string]string{
		"red":     "31",
		"green":   "32",
		"yellow":  "33",
		"blue":    "34",
		"magenta": "35",
		"cyan":    "36",
		"bold":    "1",
		"reset":   "0",
	}
)
